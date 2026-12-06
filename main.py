

from orchestrator import Orchestrator


task  = """
Реализовать калькулятор скидок.

При сумме заказа:
- До 5000 рублей: без скидки.
- От 5000 рублей: скидка 5%.
- От 10000 рублей: скидка 10%.

Отрицательная сумма вызывает ValueError.
Функция возвращает итоговую стоимость.
"""

orchestrator = Orchestrator()
orchestrator.run(task)
