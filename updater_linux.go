package main

import (
	"net/http"
	"time"
)

var httpDownload = &http.Client{Timeout: 5 * time.Minute}

func updApply() {}
