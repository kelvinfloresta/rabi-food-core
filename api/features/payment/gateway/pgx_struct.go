package payment_gateway

import "github.com/Rabi-IT/rabi-food-core/libs/database"

type PgxProfileGatewayAdapter struct {
	DB *database.PgxAdapter
}
