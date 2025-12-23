FROM golang:1.21-alpine

WORKDIR /app

COPY . .

# --- ДОБАВЛЕНА ЭТА СТРОКА ---
RUN go mod init go-service
# ----------------------------

RUN go build -o main .

CMD ["./main"]