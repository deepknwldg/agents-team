FROM python:3.12-slim

RUN pip install --no-cache-dir pytest

ENV PYTHONDONTWRITEBYTECODE=1

USER 10001