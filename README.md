# music-album-api-clean

## Overview

This project is an API application built with the clean architecture to manage music albums. It allows users to create, update, delete, and read for albums.

## Features

## Tech Stack

## Project Structure

```
.
├── adapter
│   ├── controller
│   │   ├── cli
│   │   │   ├── action
│   │   │   │   ├── album.go
│   │   │   │   └── category.go
│   │   │   ├── command
│   │   │   │   ├── album.go
│   │   │   │   └── category.go
│   │   │   └── presenter
│   │   │       └── album.go
│   │   ├── echo
│   │   │   ├── config.yaml
│   │   │   ├── handler
│   │   │   │   ├── health.go
│   │   │   │   └── index.go
│   │   │   ├── presenter
│   │   │   │   └── api.go
│   │   │   └── router
│   │   │       └── router.go
│   │   └── gin
│   │       ├── config.yaml
│   │       ├── handler
│   │       │   ├── album_test.go
│   │       │   ├── album.go
│   │       │   ├── factory.go
│   │       │   ├── health_test.go
│   │       │   ├── health.go
│   │       │   ├── index.go
│   │       │   └── user.go
│   │       ├── middleware
│   │       │   ├── cors.go
│   │       │   ├── logger.go
│   │       │   └── timeout.go
│   │       ├── presenter
│   │       │   ├── api.go
│   │       │   └── response.go
│   │       └── router
│   │           └── router.go
│   ├── gateway
│   │   ├── album_test.go
│   │   ├── album.go
│   │   ├── category_test.go
│   │   └── category.go
│   └── presenter
│       └── html
│           └── index.tmpl
├── api
│   ├── constants.go
│   └── openapi.yaml
├── build
│   └── docker
│       ├── compose.yml
│       ├── Dockerfile
│       └── external-apps
│           └── db
│               └── init.sql
├── cmd
│   ├── cli
│   │   └── main.go
│   └── server
│       └── main.go
├── entity
│   ├── album_test.go
│   ├── album.go
│   ├── category_test.go
│   ├── category.go
│   └── factory.go
├── go.mod
├── go.sum
├── infrastructure
│   ├── database
│   │   ├── config.go
│   │   └── factory.go
│   └── web
│       ├── config.go
│       ├── echo.go
│       ├── factory.go
│       └── gin.go
├── integration
│   ├── album
│   │   └── album_test.go
│   └── health
│       └── health_test.go
├── Makefile
├── pkg
│   ├── logger
│   │   └── logger.go
│   ├── networks.go
│   ├── tester
│   │   ├── mock.go
│   │   ├── mysql_suite.go
│   │   └── sqlite_suite.go
│   ├── times.go
│   └── utils.go
├── README.md
└── usecase
    ├── album_test.go
    ├── album.go
    └── category.go
```