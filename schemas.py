from pydantic import BaseModel, ConfigDict


class AgentOutput(BaseModel):
    model_config = ConfigDict(extra="forbid")


class AnalysisResult(AgentOutput):
    summary: str
    requirements: list[str]
    acceptance_criteria: list[str]
    edge_cases: list[str]
    public_interface: str


class DevelopmentResult(AgentOutput):
    code: str
    explanation: str
    changes: list[str]


class ReviewIssue(AgentOutput):
    severity: str
    description: str
    recommendation: str


class ReviewResult(AgentOutput):
    approved: bool
    summary: str
    issues: list[ReviewIssue]


class TestingResult(AgentOutput):
    code: str
    scenarios: list[str]
