#  Demo Project

[![SonarCloud](https://sonarcloud.io/images/project_badges/sonarcloud-black.svg)](https://sonarcloud.io/dashboard?id=piomin_sample-app-rhdh)
[![Bugs](https://sonarcloud.io/api/project_badges/measure?project=piomin_sample-app-rhdh&metric=bugs)](https://sonarcloud.io/dashboard?id=piomin_sample-app-rhdh)
[![Coverage](https://sonarcloud.io/api/project_badges/measure?project=piomin_sample-app-rhdh&metric=coverage)](https://sonarcloud.io/dashboard?id=piomin_sample-app-rhdh)
[![Lines of Code](https://sonarcloud.io/api/project_badges/measure?project=piomin_sample-app-rhdh&metric=ncloc)](https://sonarcloud.io/dashboard?id=piomin_sample-app-rhdh)

In this project I'm demonstrating you the most interesting features of [Backstage](https://backstage.io/) for generating app skeletons.
This skeleton was originally generated from a Spring Boot [template](https://github.com/piomin/backstage-templates/blob/master/templates/spring-boot-basic/template.yaml) and has since been ported to Go.

It exposes a small Person CRUD REST API under `/api` and an Actuator-compatible health endpoint at `/actuator/health`.

Run it locally (requires Go 1.24+):
```shell
go run .
```
The service listens on port `8080` by default (override with the `PORT` environment variable).

Run the tests:
```shell
go test ./...
```

Build and run it as a container:
```shell
docker build -t sample-app-rhdh .
docker run --rm -p 8080:8080 sample-app-rhdh
```