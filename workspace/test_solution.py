```python
import pytest
from solution import calculate_delivery_cost

def test_delivery_cost_zero_weight():
    assert calculate_delivery_cost(0, 5000) == 200

def test_delivery_cost_one_kg():
    assert calculate_delivery_cost(1, 5000) == 200

def test_delivery_cost_five_kg():
    assert calculate_delivery_cost(5, 5000) == 350

def test_delivery_cost_five_point_five_kg():
    assert calculate_delivery_cost(5.5, 5000) == 375

def test_delivery_cost_six_kg():
    assert calculate_delivery_cost(6, 5000) == 400

def test_delivery_cost_order_cost_9999():
    assert calculate_delivery_cost(10, 9999) == 350

def test_delivery_cost_order_cost_10000():
    assert calculate_delivery_cost(10, 10000) == 0

def test_delivery_cost_order_cost_10001():
    assert calculate_delivery_cost(10, 10001) == 0

def test_delivery_cost_negative_weight():
    with pytest.raises(ValueError):
        calculate_delivery_cost(-1, 5000)

def test_delivery_cost_negative_order_cost():
    with pytest.raises(ValueError):
        calculate_delivery_cost(1, -5000)
```