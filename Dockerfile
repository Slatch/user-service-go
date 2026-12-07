FROM golang:1.27-alpine

WORKDIR /app

# copy the go.mod and go.sum so that the packages to be installed
# are known in the container. ./ here is the WORKDIR, /app
COPY go.mod ./
#COPY go.sum ./

# command to install modules
RUN go mod download

# copy source code into working dir
COPY . .

# build
RUN CGO_ENABLED=0 GOOS=linux go build -o /docker-user-service ./cmd/main.go

# run the compiled binary when the container starts
CMD ["/docker-user-service"]