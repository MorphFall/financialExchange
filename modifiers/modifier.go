package modifiers

import (
	//"fmt"
	"financialExchange/enum"
)

func ModifierForOrder(traderQuantity float64) func(enum.Order) enum.Order {
    return func(order enum.Order) enum.Order {
        // Увеличиваем количество исполненных единиц
        order.Filled += traderQuantity

        // Проверяем, исполнен ли заказ полностью
        if order.Filled >= order.Quantity {
            order.Status = enum.OrderStatusFilled
        } else {
            order.Status = enum.OrderStatusPartiallyFilled
        }

        // Возвращаем изменённый заказ
        return order
    }
}

