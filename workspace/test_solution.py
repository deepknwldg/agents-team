import pytest
from solution import calculate_discounted_price

def test_no_discount_below_5000():
    assert calculate_discounted_price(4999.99) == 4999.99
    assert calculate_discounted_price(0) == 0

def test_no_discount_at_5000():
    assert calculate_discounted_price(5000) == 5000

def test_no_discount_at_9999():
    assert calculate_discounted_price(9999) == 9999

def test_10_percent_discount_at_10000():
    assert calculate_discounted_price(10000) == 9000

def test_10_percent_discount_above_10000():
    assert calculate_discounted_price(10001) == 9000.9

def test_negative_order_amount():
    with pytest.raises(ValueError):
        calculate_discounted_price(-1)
    with pytest.raises(ValueError):
        calculate_discounted_price(-1000)

def test_discounted_price_precision():
    assert calculate_discounted_price(10000.5) == 9000.45
    assert calculate_discounted_price(5000.5) == 4750.425