
#base image for go lang
FROM golang:1.25.4-alpine AS builder-stage

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

#copies entire project
COPY . . 

RUN CGO_ENABLED=0 GOOS=linux go build -o gateway .

FROM alpine:3.19 AS execution-stage

WORKDIR /app

COPY --from=builder-stage /app/gateway .

EXPOSE  8000

CMD [ "./gateway" ]

