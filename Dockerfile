# syntax=docker/dockerfile:1

FROM golang:1.25-alpine AS build
WORKDIR /app

# Module files live under src/.
COPY src/go.mod src/go.sum ./
RUN go mod download

COPY src/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/msh .

FROM alpine:3.20
RUN adduser -D -u 1000 msh
WORKDIR /home/msh

COPY --from=build /out/msh /usr/local/bin/msh

USER msh
EXPOSE 23234

# Defaults can be overridden at runtime; serve the thing over SSH.
ENV MSH_HOST=0.0.0.0 MSH_PORT=23234
ENTRYPOINT ["msh"]
CMD ["serve", "--data", "/data"]
