//go:build tools
// +build tools

package main

import (
	_ "github.com/go-chi/cors"
	_ "github.com/golang/mock/mockgen"
	_ "github.com/sachinms27/go-dig-lookup-svc/pkg/config"
	_ "github.com/sachinms27/go-dig-lookup-svc/pkg/log"
	_ "github.com/sachinms27/go-dig-lookup-svc/pkg/types"
	_ "github.com/swaggo/swag/cmd/swag"
	_ "google.golang.org/grpc"
	_ "google.golang.org/grpc/credentials/insecure"
	_ "gorm.io/driver/postgres"
	_ "gorm.io/gorm"
)
