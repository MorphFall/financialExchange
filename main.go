package main

import (
	"financialExchange/enum"
	"financialExchange/modifiers"
	storage "financialExchange/store"
	"fmt"
	"log/slog"
	"os"
	"time"
	"uuid"
)

func main() {
	options := slog.HandlerOptions{
		Level: slog.LevelInfo,
	}
	handler := slog.NewJSONHandler(os.Stdout, &options)
	logger := slog.New(handler)

	orderBook := storage.NewIndexedStorage[uuid.UUID, enum.Order](100)

	uuidOrder1 := uuid.NewV7()
	uuidOrder2 := uuid.NewV7()

	orderBuy := enum.Order{
		ID:        uuidOrder1,
		TraderID:  uuid.NewV4(),
		Side:      enum.SideBuy,
		Type:      enum.OrderTypeLimit,
		Symbo:     "BTC",
		Price:     100.00,
		Quantity:  4.0,
		Filled:    0.00,
		Status:    enum.OrderStatusNew,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	orderSell := enum.Order{
		ID:        uuidOrder2,
		TraderID:  uuid.NewV4(),
		Side:      enum.SideSell,
		Type:      enum.OrderTypeLimit,
		Symbo:     "BTC",
		Price:     98.00,
		Quantity:  2.0,
		Filled:    0.00,
		Status:    enum.OrderStatusNew,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}

	logger.Info("Order buy: ", slog.Any("order", orderBuy))
	logger.Info("Order sell: ", slog.Any("order", orderSell))
	//enum.LogValue(orderBuy, logger)
	//enum.LogValue(orderSell, logger)

	orderBook.Put(uuidOrder1, orderBuy)
	orderBook.Put(uuidOrder2, orderSell)

	orderBook.Update(uuidOrder1, modifiers.ModifierForOrder(orderSell.Quantity))

	updatedOrder, ok := orderBook.Update(uuidOrder1, modifiers.ModifierForOrder(orderSell.Quantity))
	//if ok { enum.LogValue(updatedOrder, logger) }
	if ok { logger.Info("Order updated: ", slog.Any("order", updatedOrder)) }

	updatedOrderSell, ok := orderBook.Update(uuidOrder2, modifiers.ModifierForOrder(orderBuy.Quantity))
	//if ok { enum.LogOrderState(updatedOrderSell, logger) }
	if ok { logger.Info("Order updated sell: ", slog.Any("order", updatedOrderSell)) }

	fmt.Scanln()
}
