package core

import (
	"time"
)

//
// RPC definitions.
//
// remember to capitalize all names.
//

type TaskType int

const (
	Exit TaskType = iota
	Wait
	Map
	Reduce
)

type TaskStatus int

const (
	Unassigned TaskStatus = iota
	Assigned
	Finished
)

type MapTask struct {
	TaskIndex      int
	Status         TaskStatus
	TimeStamp      time.Time
	InputFileIndex int
	InputFile      string
	OutputFiles    []string
	NReduce        int
}

type ReduceTask struct {
	TaskIndex  int
	Status     TaskStatus
	TimeStamp  time.Time
	Index      int
	InputFiles []string
	OutputFile string
}

type MapTaskRequest struct {
	TimeStamp time.Time
}

type MapTaskRequestReply struct {
	Type    TaskType
	MapTask MapTask
}

type ReduceTaskRequest struct {
	TimeStamp time.Time
}

type ReduceTaskRequestReply struct {
	Type       TaskType
	ReduceTask ReduceTask
}

type NotifyCompleteReply struct {
}
