package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

const apiPrefix = "/api/night"

func server(cfg *httpConfig, repo *GoroutineRepo) *http.Server {
	protocols := new(http.Protocols)
	protocols.SetHTTP1(true)
	protocols.SetUnencryptedHTTP2(true)

	return new(http.Server{
		Addr:              net.JoinHostPort(cfg.host, cfg.port),
		Handler:           setupRouter(repo),
		ReadHeaderTimeout: cfg.readHeaderTimeout,
		ReadTimeout:       cfg.readTimeout,
		WriteTimeout:      cfg.writeTimeout,
		IdleTimeout:       cfg.idleTimeout,
		Protocols:         protocols,
	})
}

func setupRouter(repo *GoroutineRepo) *gin.Engine {
	gin.SetMode(gin.ReleaseMode)

	r := gin.New()

	r.Use(
		gin.Logger(),
		gin.Recovery(),
	)

	h := new(gHandler{repo: repo})

	api := r.Group(apiPrefix)
	{
		api.GET("/g", h.get)
		api.POST("/g", h.post)
	}

	return r
}

type gHandler struct{ repo *GoroutineRepo }

type createGRequest struct {
	Function   string `json:"function" binding:"required"`
	State      string `json:"state" binding:"required"`
	WaitReason string `json:"wait_reason"`
}

func (h *gHandler) get(c *gin.Context) {
	ctx, cancel := context.WithTimeout(
		c.Request.Context(),
		defaultTimeout,
	)
	defer cancel()

	gs, err := h.repo.findAll(ctx)
	if err != nil {
		log.Printf("get goroutines: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "internal server error",
		})
		return
	}

	if gs == nil {
		gs = make([]Goroutine, 0)
	}

	c.JSON(http.StatusOK, gs)
}

func (h *gHandler) post(c *gin.Context) {
	var req createGRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid request body",
		})
		return
	}

	g := Goroutine{
		Function:   req.Function,
		State:      req.State,
		CreatedAt:  time.Now().UTC(),
		WaitReason: req.WaitReason,
	}

	ctx, cancel := context.WithTimeout(
		c.Request.Context(),
		defaultTimeout,
	)
	defer cancel()

	result, err := h.repo.insertOne(ctx, g)
	if err != nil {
		log.Printf("insert goroutine: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "internal server error",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"id": result.InsertedID,
	})
}
