package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Version     string
	ServiceName string
	HttpPort    int64
}

func LoadConfig(){
version := os.Getenv("VERSION")

if version == "" {	
	fmt.Println("Version is required")
	os.Exit(1)	
}

serviceName := os.Getenv("SERVICE_NAME")
if serviceName == "" {
	fmt.Println("Service name is required")
	os.Exit(1)
}

HttpPort := os.Getenv("HTTP_PORT")
if HttpPort == "" {
	fmt.Println("HTTP Port is required")
	os.Exit(1)
}

port, err := strconv.ParseInt(httpPort, 10, 64)
if err != nil {
	fmt.Println("HTTP Port must be a number")
	os.Exit(1)
}

cnf := Config{
	Version:     version,
	ServiceName: serviceName,
	HttpPort:    port,
}
