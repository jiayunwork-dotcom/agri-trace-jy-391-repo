FROM golang:1.21-alpine
ENV GOTOOLCHAIN=local
WORKDIR /app
COPY . /app
RUN go build -o /app/bin .
CMD ["sh"]
