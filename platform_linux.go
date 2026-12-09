package main

import (
	"net/http"
	"time"
)

// ---- pad_linux ----
func padRead() padState { return padState{} }

// ---- steam_linux ----
func steamInit()            {}
func steamUnlock(id string) {}
func steamTick()            {}

// ---- updater_linux ----
var httpDownload = &http.Client{Timeout: 5 * time.Minute}

func updApply() {}
