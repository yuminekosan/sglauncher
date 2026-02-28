package app

import "fmt"

type orchestrator struct{}

func NewOrchestrator() *orchestrator {
	return &orchestrator{}
}

func (o *orchestrator) Doctor() {
	fmt.Println("Doctor is work")
}

func (o *orchestrator) Launch() {
	fmt.Println("Launch is work")
}

func (o *orchestrator) Sync() {
	fmt.Println("Sync is work")
}