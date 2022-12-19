FROM golang:1.17-alpine

WORKDIR  /app 

# COPY go.mod ./
# COPY go.sum ./


COPY . .
RUN go mod download

RUN go build -o /teching_platform 


EXPOSE 2000
CMD [ "/teching_platform" ]

