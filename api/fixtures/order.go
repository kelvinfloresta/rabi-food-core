package fixtures

import (
	"net/http"
	"testing"

	"github.com/Rabi-IT/rabi-food-core/features/order"
	g "github.com/Rabi-IT/rabi-food-core/features/order/gateway"
	c "github.com/Rabi-IT/rabi-food-core/features/order/usecases"
	"github.com/Rabi-IT/rabi-food-core/libs/errs"

	"github.com/stretchr/testify/require"
)

type orderFixture struct {
	URI           string
	BackofficeURI string
}

var Order = orderFixture{URI: "/order/", BackofficeURI: "/backoffice/order/"}

func (orderFixture) Create(t *testing.T, input *c.CreateInput, auth RequestContext) string {
	t.Helper()
	Body := input
	if Body == nil {
		Body = &c.CreateInput{
			Items: []c.OrderItem{
				{
					ProductID: Product.Create(t, nil, auth),
					Quantity:  1,
				},
			},
			Notes: "Notes",
		}
	}

	id := ""
	HTTP.NewClient(t, auth).
		POST(Order.URI).
		WithJSON(Body).
		Expect().
		Status(http.StatusCreated).
		Body().Decode(&id)

	return id
}

func (orderFixture) GetByID(t *testing.T, id string, auth RequestContext) (g.GetByIDOutput, int) {
	t.Helper()
	require.NotEmpty(t, id)

	found := g.GetByIDOutput{}

	obj := HTTP.NewClient(t, auth).
		GET(Order.URI + id).
		Expect().Status(http.StatusOK)

	response := obj.Raw()

	obj.JSON().Object().Decode(&found)

	err := response.Body.Close()
	require.NoError(t, err)

	return found, response.StatusCode
}

func (orderFixture) ExpectFulfillmentStatus(
	t *testing.T,
	id string,
	expectedStatus order.FulfillmentStatus,
	auth RequestContext,
) {
	t.Helper()
	found, httpStatus := Order.GetByID(t, id, auth)
	require.Equal(t, http.StatusOK, httpStatus)
	require.Equal(t, expectedStatus, found.FulfillmentStatus)
}

func (orderFixture) Patch(t *testing.T, id string, input *g.PatchValues, auth RequestContext) *errs.ApiError {
	t.Helper()
	require.NotEmpty(t, id)

	obj := HTTP.NewClient(t, auth).
		PATCH(Order.URI + id).
		WithJSON(input).
		Expect()

	raw := obj.Raw()

	if raw.StatusCode != http.StatusOK && raw.StatusCode != http.StatusNotFound {
		appErr := errs.ApiError{}
		obj.JSON().Object().Decode(&appErr)
		err := raw.Body.Close()
		require.NoError(t, err)

		return &appErr
	}

	return nil
}

func (orderFixture) ConfirmPayment(
	t *testing.T,
	orderID string,
	input *c.ConfirmPaymentInput,
	token string,
) *errs.ApiError {
	t.Helper()

	obj := HTTP.NewClient(t, RequestContext{Token: token}).
		POST(Order.URI + orderID + "/payments/confirm").
		WithJSON(input).
		Expect()

	raw := obj.Raw()

	if raw.StatusCode == http.StatusNotFound {
		return &errs.ApiError{Status: raw.StatusCode}
	}

	if raw.StatusCode != http.StatusOK {
		appErr := errs.ApiError{}
		obj.JSON().Object().Decode(&appErr)
		err := raw.Body.Close()
		require.NoError(t, err)

		return &appErr
	}

	return nil
}
