def calculate_discounted_price(order_amount: float) -> float:
    if order_amount < 0:
        raise ValueError("Сумма заказа не может быть отрицательной.")
    elif order_amount < 5000:
        return order_amount
    elif order_amount < 10000:
        return order_amount * 0.95
    else:
        return order_amount * 0.90
