FROM golang:1.25 AS build
LABEL authors="Vitalie Balanici"

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o bin .

FROM busybox

WORKDIR /app
COPY --from=build /app/bin .
COPY --from=build /app/www ./www

EXPOSE 8080
CMD [ "/app/bin" ]