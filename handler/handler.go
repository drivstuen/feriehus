package handler

import (
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"time"

	readcfg "github.com/Sigdriv/go-pkg/readCfg"
	"github.com/drivstuen/feriehus/utils"
	"github.com/gin-gonic/gin"

	"github.com/sirupsen/logrus"
	"gopkg.in/yaml.v3"
)

type Handler struct {
	Config    Config `yaml:",inline"`
	Validator utils.Validator
}

type Config struct {
	Port string `yaml:"port" validate:"required"`
}

// func CreateHandler() (srv Handler) {
// 	data, err := os.ReadFile("./cfg/cfg.yml")
// 	if err != nil {
// 		logrus.Fatalf("Failed reading config file >> %v", err)
// 	}

// 	err = yaml.Unmarshal(data, &srv)
// 	if err != nil {
// 		logrus.Fatalf("Failed parsing config file >> %v", err)
// 	}

// 	srv.resolveFileReferences(&srv)

// 	srv.Validator = validator.New()
// 	err = srv.Validator.Struct(srv.Config)
// 	if err != nil {
// 		logrus.Fatalf("Config validation failed >> %v", err)
// 	}

// 	return srv
// }

func CreateHandler() (srv Handler) {
	data, err := os.ReadFile("./cfg/cfg.yml")
	if err != nil {
		logrus.Fatalf("Failed reading config file >> %v", err)
	}

	err = yaml.Unmarshal(data, &srv)
	if err != nil {
		logrus.Fatalf("Failed unmarshalling config file >> %v", err)
	}

	readcfg.ResolveFileReferences(&srv)

	err = srv.Validator.VerifyStruct(&srv)
	if err != nil {
		logrus.Fatalf("Config validation failed >> %v", err)
	}

	return
}

func (srv *Handler) CreateGinGroup(templateFS fs.FS) {
	router := gin.New()

	apiRouter := router.Group("/api")
	apiRouter.GET("/apartments/:id", srv.HandleGetApartment)
	apiRouter.GET("/apartments", srv.HandleGetApartments)

	apiRouter.Use(func(c *gin.Context) {
		start := time.Now()
		c.Next()

		logrus.WithFields(logrus.Fields{
			"status":  c.Writer.Status(),
			"method":  c.Request.Method,
			"path":    c.Request.URL.Path,
			"latency": time.Since(start),
		}).Info("Request handled")
	})

	templateFiles, err := fs.Sub(templateFS, "template")
	if err != nil {
		logrus.Fatalf("Failed to create sub filesystem for templates >> %v", err)
	}

	router.GET("/", func(ctx *gin.Context) {
		ctx.Redirect(http.StatusMovedPermanently, "/template/properties.html")
	})
	router.StaticFS("/template", http.FS(templateFiles))
	router.Static("/images", "./data/images") // see the images options below

	router.Run(fmt.Sprintf(":%s", srv.Config.Port))
}

func (*Handler) getLog(c *gin.Context) *logrus.Logger {
	url := c.Request.URL
	logger := logrus.New()

	logger.WithFields(logrus.Fields{
		"method": c.Request.Method,
		"url":    url.String(),
	})

	return logger
}
