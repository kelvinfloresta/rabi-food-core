#!/usr/bin/env bash
# Runs the API's migrate command as a one-off ECS task inside the VPC, where the private database is
# reachable, prints its log and fails unless it exits 0.
#
#   run-migrate-task.sh [--image <image>] [--env KEY=value] <migrate args...>
#
# --image registers a task revision with that image first (a release); otherwise the latest revision runs.
set -euo pipefail

CLUSTER=rabi-food
FAMILY=rabi-food-migrate
SERVICE=rabi-food-api
CONTAINER=migrate
LOG_GROUP=/ecs/rabi-food-migrate

image=""
extra_env=()
while [ $# -gt 0 ]; do
  case "$1" in
    --image) image=$2; shift 2 ;;
    --env) extra_env+=("$2"); shift 2 ;;
    *) break ;;
  esac
done
if [ $# -eq 0 ]; then
  echo "usage: $0 [--image <image>] [--env KEY=value] <migrate args...>" >&2
  exit 2
fi

json() { python3 -c "$1" "${@:2}"; }

task_def=$FAMILY
if [ -n "$image" ]; then
  current=$(aws ecs describe-task-definition --task-definition "$FAMILY" --query taskDefinition --output json)
  revision=$(json '
import json, sys
d = json.loads(sys.argv[1])
d["containerDefinitions"][0]["image"] = sys.argv[2]
for k in ("taskDefinitionArn", "revision", "status", "requiresAttributes", "compatibilities",
          "registeredAt", "registeredBy"):
    d.pop(k, None)
print(json.dumps(d))' "$current" "$image")
  task_def=$(aws ecs register-task-definition --cli-input-json "$revision" \
    --query taskDefinition.taskDefinitionArn --output text)
fi

# The task joins the API's subnets and security group: the database accepts that group only.
network=$(aws ecs describe-services --cluster "$CLUSTER" --services "$SERVICE" \
  --query 'services[0].networkConfiguration' --output json)

overrides=$(json '
import json, sys
env = [dict(zip(("name", "value"), kv.split("=", 1))) for kv in sys.argv[3:]]
print(json.dumps({"containerOverrides": [{
    "name": sys.argv[1], "command": ["./migrate", *sys.argv[2].split("\x1f")], "environment": env}]}))' \
  "$CONTAINER" "$(IFS=$'\x1f'; echo "$*")" "${extra_env[@]}")

result=$(aws ecs run-task --cluster "$CLUSTER" --task-definition "$task_def" \
  --network-configuration "$network" --overrides "$overrides" --output json)
task_arn=$(json '
import json, sys
tasks = json.loads(sys.argv[1]).get("tasks") or [{}]
print(tasks[0].get("taskArn", ""))' "$result")
if [ -z "$task_arn" ]; then
  echo "The migrate task did not start: $result" >&2
  exit 1
fi

echo "Running $task_def: ./migrate $*"

print_log() {
  local stream="$CONTAINER/$CONTAINER/${task_arn##*/}" lines=""
  # The log driver can lag a few seconds behind the task.
  for _ in 1 2 3 4 5; do
    lines=$(aws logs get-log-events --log-group-name "$LOG_GROUP" --log-stream-name "$stream" --start-from-head \
      --query 'events[].[message]' --output text 2>/dev/null || true)
    [ -n "$lines" ] && break
    sleep 3
  done
  echo "${lines:-(no log lines in $LOG_GROUP/$stream)}"
}

# The waiter gives up after 10 minutes; a task left behind could still change the schema after CI failed.
if ! aws ecs wait tasks-stopped --cluster "$CLUSTER" --tasks "$task_arn"; then
  echo "The migrate task did not finish in time; stopping it." >&2
  aws ecs stop-task --cluster "$CLUSTER" --task "$task_arn" --reason "CI wait timed out" >/dev/null
  print_log
  exit 1
fi

exit_code=$(aws ecs describe-tasks --cluster "$CLUSTER" --tasks "$task_arn" \
  --query "tasks[0].containers[?name=='$CONTAINER'].exitCode | [0]" --output text)
print_log

if [ "$exit_code" != "0" ]; then
  echo "The migrate task failed (exit code $exit_code):" >&2
  aws ecs describe-tasks --cluster "$CLUSTER" --tasks "$task_arn" --query 'tasks[0].stoppedReason' --output text >&2
  exit 1
fi
