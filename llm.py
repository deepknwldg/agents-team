import os

from typing import TypeVar
from dotenv import load_dotenv
from openai import OpenAI
from pydantic import BaseModel

load_dotenv()

T = TypeVar("T", bound=BaseModel)

client = OpenAI(
    api_key=os.getenv("OPENAI_API_KEY"),
    base_url=os.getenv("OPENAI_BASE_URL"),
    timeout=120,
)


def generate(system_prompt: str, user_prompt: str, response_model: type[T]) -> T:
    response = client.chat.completions.parse(
        model=os.getenv("MODEL"),
        messages=[
            {"role": "system", "content": system_prompt},
            {"role": "user", "content": user_prompt},
        ],
        response_format=response_model,
    )

    message = response.choices[0].message

    if message.refusal:
        raise RuntimeError(message.refusal)

    if message.parsed is None:
        raise RuntimeError("Не удалось получить структурированный ответ")

    return message.parsed
