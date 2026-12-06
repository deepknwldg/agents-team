def calculate_discounted_price(order_amount: float) -> float:
    """
    Рассчитывает итоговую стоимость заказа с учетом скидки.

    :param order_amount: Сумма заказа в рублях.
    :return: Итоговая стоимость заказа после применения скидки.
    :raises ValueError: Если сумма заказа отрицательная.
    """
    if order_amount < 0:
        raise ValueError("Сумма заказа не может быть отрицательной")

    if order_amount < 5000:
        discount = 0
    elif order_amount < 10000:
        discount = 0.05
    else:
        discount = 0.10

    discounted_price = order_amount * (1 - discount)
    return round(discounted_price, 2)