FROM node:22-alpine AS web
WORKDIR /web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /web/dist ./web/dist
RUN CGO_ENABLED=0 go build -o /keyrace ./cmd/keyrace

FROM gcr.io/distroless/static
COPY --from=build /keyrace /keyrace
ENV DB_PATH=/data/keyrace.db
EXPOSE 8080
ENTRYPOINT ["/keyrace"]
