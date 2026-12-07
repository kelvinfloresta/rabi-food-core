# 009. Sinais de observabilidade: wide event, spans e métricas

- Status: Aceita
- Data: 2026-11-26

## Contexto
Quando algo falha em produção, precisamos descobrir rápido o que aconteceu com aquele pedido, aquela assinatura ou aquele cliente, e de onde veio o problema: do nosso código, do banco ou de um serviço externo. Ao mesmo tempo, logs são cobrados por volume. Uma linha de log a cada passo custa caro e ainda deixa a resposta espalhada.

## Decisão
- Cada pergunta tem um sinal responsável, e um sinal não faz o trabalho do outro.
- Uma requisição gera uma única linha de log, com tudo o que se sabe sobre ela.
- O código do erro diz onde a falha aconteceu, sem precisar ler texto nem ter traces.
- Os nomes dos campos seguem o padrão do OpenTelemetry, para que a adoção futura de traces não mude os logs.

Na prática:
- **Wide event (log):** uma linha por requisição ou execução de cron, com o contexto do domínio (IDs da entidade, loja) e, quando falha, o código do erro (`error.type`) e a causa. Responde "o que aconteceu com esta requisição". No Loki, só os labels (`service`, `env`, `level`) são indexados e precisam de poucos valores; os campos da linha são lidos na consulta e podem ter muitos, como os IDs que acham o request de um cliente.
- **O código do erro é atribuído uma vez**, onde a falha é detectada (no gateway, ao falhar o banco ou um serviço externo; no caso de uso, ao violar uma regra). Quem chama só acrescenta texto, para não esconder o ponto da falha nem mudar a resposta. A exceção é quando o código de quem chama muda o que o cliente deve fazer (por exemplo, `SIGNUP_SIGNIN_FAILED`: a conta foi criada, basta entrar).
- **A causa é lida no topo:** quando o erro vem do banco, a linha registra o banco (`db.system.name`) e o código do Postgres (`db.response.status_code`, ex.: `23505` duplicado, `57014` timeout), sem que cada gateway precise informar. O detalhe do erro do banco, que traz os valores da linha que falhou, nunca vai para o log.
- **Spans (traces):** o caminho e o tempo de uma requisição — qual serviço chamou qual, qual consulta ou chamada externa rodou e quanto demorou. Não adotados enquanto a API for um serviço só (veja "Quando adotar traces"). Tempos por chamada e listas de chamadas não entram no log.
- **Métricas (Prometheus):** contagens e taxas para painéis e alertas. Alertas olham métricas, não consultas de log.

## Volume e amostragem
- Hoje, 100% das linhas vão para o Grafana Cloud: o volume cabe no plano gratuito e custa pouco perto da receita.
- Quando o volume crescer a ponto de pesar, a amostragem fica no Alloy, não na API: todos os erros e requests lentos, e só uma parte dos normais (por exemplo, 5%). A API continua escrevendo todas as linhas.
- Os campos da linha crescem conforme as investigações pedem: depois de um incidente, acrescentar o campo que fez falta.
- Uma linha só é escrita no fim do request. Se o processo morrer de repente (OOM kill, container derrubado), as linhas dos requests em andamento se perdem; a pista vem da AWS (motivo da saída do container) e da métrica de memória, que um alerta de saturação deve acompanhar.

## Consequências
Fica mais fácil:
- Encontrar e contar falhas por um único campo (`error.type`) e saber quando a causa é o banco, sem busca textual.
- Adotar OpenTelemetry depois: os campos de erro e de banco já têm os nomes dos atributos dos spans.

Fica mais difícil, e aceitamos:
- Sem traces, a lentidão de uma chamada específica dentro de uma requisição não é visível; só a duração total.
- Detectar a causa no topo depende de todo erro ser encadeado com `%w`. Erros de conversão de dados e timeouts genéricos não são marcados como do banco.

## Quando adotar traces
Referência: [Logging Sucks](https://loggingsucks.com/), de Boris Tane. Traces e wide events se complementam: o trace mostra o caminho do request entre serviços, e o wide event, o contexto dentro de cada serviço. O ideal é o wide event ser o próprio span, com todo o contexto como atributos.

Num monólito, o caminho entre serviços não existe, e o código do erro já localiza a falha. Traces só acrescentariam o tempo de cada chamada, a um custo maior: mais uma peça para manter e cerca de duas vezes e meia o volume do log por request.

Adotar quando:
- a API se dividir em mais de um serviço, e um request passar a gerar uma linha em cada um; ou
- for preciso ver qual chamada deixou um request lento, e a duração total não bastar.

Como adotar:
- O middleware do wide event copia os campos da linha para o span raiz do request. Os nomes já seguem o OpenTelemetry, então a cópia é direta, e a linha ganha o `trace_id`.
- O span passa a ser a fonte principal. O log fica para o que não nasce de um request (inicialização, cron) até haver confiança nos traces.
- Amostragem pelo resultado: guardar todos os erros e requests lentos, e só uma parte dos normais.
