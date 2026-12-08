from pathlib import Path

from agents import analyst, developer, reviewer, tester

from state import TaskState
from tools import run_tests


class Orchestrator:

    def run(self, task: str) -> TaskState:

        state = TaskState(task=task)

        workspace = Path("workspace")
        workspace.mkdir(exist_ok=True)

        # 1. Аналитика

        state.analysis = analyst.run(task)

        requirements = state.analysis.model_dump_json(indent=2)

        (workspace / "requirements.json").write_text(requirements, encoding="utf-8")

        # 2. Независимая генерация тестов

        state.testing = tester.run(requirements)

        (workspace / "test_solution.py").write_text(
            state.testing.code, encoding="utf-8"
        )

        # 3. Цикл разработки

        for iteration in range(1, 6):

            state.iteration = iteration

            print(f"\n--- Iteration {iteration} ---")

            previous_code = state.development.code if state.development else ""

            review_feedback = state.review.model_dump_json() if state.review else ""

            state.development = developer.run(f"""
                Исходная задача:
                {state.task}

                Требования:
                {requirements}

                Предыдущий код:
                {previous_code}

                Замечания ревьюера:
                {review_feedback}

                Ошибки тестирования:
                {state.test_result}
            """)

            # 4. Ревью

            state.review = reviewer.run(f"""
                Требования:
                {requirements}

                Реализация:
                {state.development.code}
            """)

            if not state.review.approved:

                for issue in state.review.issues:
                    print(f"[{issue.severity}] " f"{issue.description}")

                continue

            # 5. Сохранение реализации

            (workspace / "solution.py").write_text(
                state.development.code, encoding="utf-8"
            )

            # 6. Запуск тестов

            success, state.test_result = run_tests()

            print(state.test_result)

            if success:

                state.completed = True

                print("SUCCESS: Задача выполнена")

                return state

        print("FAILED: Превышен лимит итераций")

        return state
