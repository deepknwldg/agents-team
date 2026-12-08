from typing import Generic, TypeVar
from pydantic import BaseModel
from llm import generate

from schemas import (
    AnalysisResult,
    DevelopmentResult,
    ReviewResult,
    TestingResult,
)

T = TypeVar("T", bound=BaseModel)


class Agent(Generic[T]):
    def __init__(self, name: str, system_prompt: str, response_model: type[T]):
        self.name = name
        self.system_prompt = system_prompt
        self.response_model = response_model

    def run(self, context: str) -> T:
        print(f"[{self.name}] Выполяю задачу...")

        return generate(
            system_prompt=self.system_prompt,
            user_prompt=context,
            response_model=self.response_model,
        )


analyst = Agent(
    "Analyst",
    """
    Ты системный аналитик.
    Сформируй функциональные требования,
    граничные случаи и критерии приемки.
    Определи публичный интерфейс Python-функции.
    Не пиши реализацию.
    """,
    response_model=AnalysisResult,
)

developer = Agent(
    "Developer",
    """
    Ты Senior Python Developer.
    Напиши код согласно требованиям.
    Учитывай замечания ревьюера и ошибки тестов.
    Возвращай только Python-код без Markdown.
    """,
    response_model=DevelopmentResult,
)

reviewer = Agent(
    "Reviewer",
    """
    Ты Senior Code Reviewer.
    Проверь код на соответствие требованиям.
    Если ошибок нет, верни только APPROVED.
    Иначе перечисли необходимые исправления.
    """,
    response_model=ReviewResult,
)

tester = Agent(
    "Tester",
    """
    Ты QA Automation Engineer.
    Напиши pytest-тесты на основании требований.
    Импортируй проверяемую функцию из solution.
    Проверь граничные и негативные сценарии.
    Возвращай только Python-код без Markdown.
    """,
    response_model=TestingResult,
)
