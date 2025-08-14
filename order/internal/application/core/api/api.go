package api

import (
	"github.com/joseguilherme-fs/microservices/order/internal/application/core/domain"
	"github.com/joseguilherme-fs/microservices/order/internal/ports"
)

type Application struct {
	db      ports.DBPort
	payment ports.PaymentPort
}

func NewApplication(db ports.DBPort, payment ports.PaymentPort) *Application {
	return &Application{
		db:      db,
		payment: payment,
	}
}

func (a Application) PlaceOrder(order domain.Order) (domain.Order, error) {

	// validação
	totalItems := 0
    for _, item := range order.Items {
        totalItems += item.Quantity
    }
    if totalItems > 50 {
        return domain.Order{}, status.Errorf(
            codes.InvalidArgument,
            "order has %d items in total, which exceeds the maximum allowed of 50.",
            totalItems,
        )
    }

	// salva o pedido 
	err := a.db.Save(&order)
	if err != nil {
		return domain.Order{}, err
	}

	// processa o pagamento 
	paymentErr := a.payment.Charge(&order)
	if paymentErr != nil {
		return domain.Order{}, paymentErr
	}
	return order, nil
}

