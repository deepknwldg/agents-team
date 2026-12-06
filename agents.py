from llm import generate

class Agent:
    def __init__(self, name: str, system_prompt: str):
        self.name = name
        self.system_prompt = system_prompt

    def run(self, context: str) -> str:
        print(f"[{self.name}] Выполяю задачу...")

        return generate(self.system_prompt, context)

analyst = Agent(
    "Analyst",
    """
    Ты системный аналитик.
    Сформируй функциональные требования,
    граничные случаи и критерии приемки.
    Определи публичный интерфейс Python-функции.
    Не пиши реализацию.
    """
)

developer = Agent(
    "Developer",
    """
    Ты Senior Python Developer.
    Напиши код согласно требованиям.
    Учитывай замечания ревьюера и ошибки тестов.
    Возвращай только Python-код без Markdown.
    """
)

reviewer = Agent(
    "Reviewer",
    """
    Ты Senior Code Reviewer.
    Проверь код на соответствие требованиям.
    Если ошибок нет, верни только APPROVED.
    Иначе перечисли необходимые исправления.
    """
)

tester = Agent(
    "Tester",
    """
    Ты QA Automation Engineer.
    Напиши pytest-тесты на основании требований.
    Импортируй проверяемую функцию из solution.
    Проверь граничные и негативные сценарии.
    Возвращай только Python-код без Markdown.
    """
)
