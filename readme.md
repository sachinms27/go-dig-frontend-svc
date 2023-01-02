## Front-End Service

This repository contains all the source code files that form the Front-End Service component in the project [go-dig](https://github.com/sachinms27/go-dig).

The front-end service is a light-weight service written in Go. Below are the objectives of this microservice:

* Expose REST Api endpoint to allow users to perform DNS lookup/dig.
* Expose REST Api endpoint to view all the DNS queries in its history.
* Stores DNS queries ordered by timestamp inside a Postgres Database.
* DNS lookups are performed via the [lookup-service](https://github.com/sachinms27/lookup-svc) component in the project [go-dig](https://github.com/sachinms27/go-dig).
* Follow clean architecture REST Api implementation by implementing dependency injection for all packages across the source code as needed.
* Structured logging using [zap](https://github.com/uber-go/zap)
* HTTP framework using [chi](https://github.com/go-chi/chi)
* Database integration using [gorm](https://github.com/go-gorm/gorm)
* Documentation as code using [http-swagger](https://github.com/swaggo/http-swagger)
* App settings exposed via the [settings.json](./settings.json) file.

### Run

Follow instructions on the [README](https://github.com/sachinms27/go-dig) page of the go-dig project to run the go-workspace end-to-end. 
