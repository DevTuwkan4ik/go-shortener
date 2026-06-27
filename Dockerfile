# --- Сборка статического бинарника ---
FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /app/server .

# --- Минимальный финальный образ ---
FROM scratch
COPY --from=build /app/server /server
ENV ADDR=":8080"
EXPOSE 8080
ENTRYPOINT ["/server"]
