# Usa uma imagem do Go para compilar a aplicação (estágio de build)
FROM golang:1.22-bookworm AS builder

# Instala a biblioteca C do SQLite e outras dependências
RUN apt-get update && apt-get install -y --no-install-recommends \
    libsqlite3-dev ca-certificates gcc

# Habilita o CGO para o compilador Go, corrigindo o erro que você teve
ENV CGO_ENABLED=1
WORKDIR /app

# Copia os arquivos de dependência e baixa os módulos
COPY go.mod go.sum ./
RUN go mod download

# Copia o código-fonte da sua aplicação
COPY . .

# Compila sua aplicação, gerando um binário executável
RUN go build -o myapp server.go

# --- Estágio final (imagem mais leve para rodar a aplicação) ---
FROM debian:bookworm-slim

# Instala apenas as bibliotecas de runtime necessárias (incluindo a do SQLite)
RUN apt-get update && apt-get install -y --no-install-recommends \
    libsqlite3-0 ca-certificates && rm -rf /var/lib/apt/lists/*

WORKDIR /app

# Copia o binário compilado do estágio de build
COPY --from=builder /app/myapp .

# Cria a pasta para o arquivo do banco de dados persistente
RUN mkdir -p data

# Define o comando que será executado quando o container iniciar
CMD ["./myapp"]