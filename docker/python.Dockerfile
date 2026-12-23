FROM python:3.11-slim
ARG BUILD_TIMESTAMP=unknown
WORKDIR /app
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt
COPY main.py .
EXPOSE 8000
ENV PORT=8000
ENV BUILD_TIMESTAMP=${BUILD_TIMESTAMP}
CMD ["uvicorn", "main:app", "--host", "0.0.0.0", "--port", "8000"]
