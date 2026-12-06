from pathlib import Path
from agents import analyst, developer, reviewer, tester
from state import TaskState
from tools import run_tests


class Orchestrator:
    def run(self, task: str):
        state = TaskState(task=task)

        workspace = Path("workspace")
        workspace.mkdir(exist_ok=True)

        state.requirements = analyst.run(task)

        (workspace / "requirements.txt").write_text(
            state.requirements, encoding="utf-8"
        )

        for iteration in range(1, 6):
            state.iteration = iteration

            print(f"\n=== Iteration {iteration} ===")
            state.code = developer.run(f"""
                Требования:
                {state.requirements}

                Предыдущий код:
                {state.code}

                Замечания:
                {state.review}  

                Результаты тестов:
                {state.test_result}
            """)

            state.review = reviewer.run(f"""
                Требования:
                {state.requirements}

                Код:
                {state.code}
            """)

            print(state.review)

            if state.review.strip() != "APPROVED":
                continue

            if not state.tests:
                state.tests = tester.run(state.requirements)

            (workspace / "solution.py").write_text(state.code, encoding="utf-8")

            (workspace / "test_solution.py").write_text(state.tests, encoding="utf-8")

            success, state.test_result = run_tests()
            print(state.test_result)
            if success:
                state.completed = True
                return state

            print("Тесты не пройдены. Исправляем код.")

        print("Превышен лимит итераций.")
        return state
