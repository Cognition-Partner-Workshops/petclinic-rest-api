# syntax=docker/dockerfile:1
FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/petclinic ./cmd/petclinic

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/petclinic /petclinic
EXPOSE 9977
ENTRYPOINT ["/petclinic"]
