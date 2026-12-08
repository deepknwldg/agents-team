from dataclasses import dataclass

from schemas import (
    AnalysisResult,
    DevelopmentResult,
    ReviewResult,
    TestingResult,
)


@dataclass
class TaskState:
    task: str

    analysis: AnalysisResult | None = None
    development: DevelopmentResult | None = None
    review: ReviewResult | None = None
    testing: TestingResult | None = None

    test_result: str = ""

    iteration: int = 0
    completed: bool = False
