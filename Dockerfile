FROM python:3.13-slim
ENV PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1
WORKDIR /app
COPY pyproject.toml ./
COPY asimovbot ./asimovbot
COPY plugins ./plugins
ENV LISTEN=:8080 DATA_DIR=/app/data PLUGIN_DIR=/app/plugins
EXPOSE 8080
CMD ["python", "-m", "asimovbot.gateway"]
