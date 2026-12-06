from dataclasses import dataclass

@dataclass
class TaskState:
    task: str
    requirements: str = ""
    code: str = ""
    review: str = ""
    tests: str = ""
    test_result: str = ""
    iteration: int = 0
    completed: bool = False
