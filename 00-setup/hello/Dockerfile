FROM golang:1.27.4
WORKDIR /src
COPY go.mod ./
COPY 00-setup/hello ./00-setup/hello
RUN go build -o /hello ./00-setup/hello
CMD ["/hello"]