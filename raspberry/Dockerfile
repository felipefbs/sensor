# Usa uma imagem oficial do Python slim (leve) baseada em Debian
FROM python:3.11-slim-bookworm

# Define o diretório de trabalho dentro do container
WORKDIR /app

# Instala dependências do sistema operacional necessárias para o GPIO
RUN apt-get update && apt-get install -y --no-install-recommends \
    libgpiod2 \
    && rm -rf /var/lib/apt/lists/*

# Copia o arquivo de requerimentos primeiro (aproveita o cache de camadas do Docker)
COPY requirements.txt .

# Instala as bibliotecas Python
RUN pip install --no-cache-dir -r requirements.txt

# Copia o script Python para dentro do container
COPY sensor.py .

# Comando que será executado quando o container iniciar
CMD ["python", "-u", "sensor.py"]

