package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"

	hello_pb "{{ .name }}/api/hello"
	"{{ .name }}/conf"
	hello_svc "{{ .name }}/service/hello"

	"github.com/gin-gonic/gin"
	"github.com/go-kratos/swagger-api/openapiv2"
	"gitlab.carizon.work/software/see/infra/hermes/slardar/pkg/configer"
)

var confPath = flag.String("c", "conf/config.yaml", "config path")

func main() {
	flag.Parse()
	config := conf.Config{}
	err := configer.ParseConfig(*confPath, &config)
	if err != nil {
		log.Fatal(err)
	}

	router := gin.Default()
	router.GET("/q/*path", gin.WrapH(openapiv2.NewHandler()))
	registerRouter(router)
	quit := make(chan os.Signal)
	signal.Notify(quit, os.Interrupt)
	server := &http.Server{
		Addr:    ":" + config.Port,
		Handler: router,
	}

	go func() {
		<-quit
		log.Println("receive interrupt signal")
		if err := server.Close(); err != nil {
			log.Fatal("Server Close:", err)
		}
	}()

	if err := server.ListenAndServe(); err != nil {
		if err == http.ErrServerClosed {
			log.Println("Server closed under request")
		} else {
			log.Fatal("Server closed unexpect")
		}
	}
	log.Println("Server exiting")
}

func registerRouter(router *gin.Engine) {
	//TODO: Add router for module service and Add middlewares
	hello_pb.RegisterHelloHTTPServer(router, &hello_svc.HelloService{})
}
