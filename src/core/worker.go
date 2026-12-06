package core

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"io"
	"log"
	"net/rpc"
	"os"
	"sort"
	"time"
)

// Map functions return a slice of KeyValue.
type KeyValue struct {
	Key   string
	Value string
}

// use ihash(key) % NReduce to choose the reduce
// task number for each KeyValue emitted by Map.
func ihash(key string) int {
	h := fnv.New32a()
	h.Write([]byte(key))
	return int(h.Sum32() & 0x7fffffff)
}

var coordSockName string // socket for coordinator

// main/mrworker.go calls this function.
func Worker(sockname string, mapf func(string, string) []KeyValue,
	reducef func(string, []string) string) {

	coordSockName = sockname

	for {
		// check for map task
		mapTaskRequest := MapTaskRequest{
			TimeStamp: time.Now(),
		}
		mapTaskRequestReply := MapTaskRequestReply{}
		resMap := call("Coordinator.RequestMapTask", &mapTaskRequest, &mapTaskRequestReply)
		if !resMap {
			break
		}

		if mapTaskRequestReply.Type == Map {
			doMap(&mapTaskRequestReply.MapTask, mapf)
			continue
		} else if mapTaskRequestReply.Type == Wait {
			time.Sleep(1 * time.Second)
			continue
		} else if mapTaskRequestReply.Type == Exit {
			os.Exit(0)
		}

		if mapTaskRequestReply.Type != Reduce {
			break
		}

		// check for reduce task
		reduceTaskRequest := ReduceTaskRequest{
			TimeStamp: time.Now(),
		}
		reduceTaskRequestReply := ReduceTaskRequestReply{}
		resReduce := call("Coordinator.RequestReduceTask", &reduceTaskRequest, &reduceTaskRequestReply)
		if !resReduce {
			break
		}

		if reduceTaskRequestReply.Type == Reduce {
			doReduce(&reduceTaskRequestReply.ReduceTask, reducef)
			continue
		} else if reduceTaskRequestReply.Type == Wait {
			time.Sleep(1 * time.Second)
			continue
		} else if reduceTaskRequestReply.Type == Exit {
			os.Exit(0)
		} else {
			break
		}
	}
}

func doMap(mapTask *MapTask, mapf func(string, string) []KeyValue) {
	file, err := os.Open(mapTask.InputFile)
	if err != nil {
		log.Fatalf("cannot open %v", mapTask.InputFile)
	}

	content, err := io.ReadAll(file)
	if err != nil {
		log.Fatalf("cannot read %v", mapTask.InputFile)
	}
	file.Close()

	// list of all KV pairs for the entire file content
	kvCombined := mapf(mapTask.InputFile, string(content))

	// now we need to divide the KV pairs into `NReduce` files
	// by bucketing each key into a (0 to (NReduce-1)) bucket

	intermediate := make([][]KeyValue, mapTask.NReduce)
	for _, kv := range kvCombined {
		reduceIndex := ihash(kv.Key) % mapTask.NReduce
		intermediate[reduceIndex] = append(intermediate[reduceIndex], kv)
	}

	// output the result into file mr-<inputfileindex>-<reduce-index>
	// basically, for the input file that this worker receives, first
	// get all the KV pairs (kvCombined). Then, divide this list into
	// `NReduce` buckets by mapping each Key in the list against a bucket

	for reduceIndex, kva := range intermediate {
		oname := fmt.Sprintf("mr-%d-%d", mapTask.InputFileIndex, reduceIndex)
		ofile, _ := os.CreateTemp("", oname)
		enc := json.NewEncoder(ofile)
		for _, kv := range kva {
			enc.Encode(&kv)
		}
		ofile.Close()
		os.Rename(ofile.Name(), oname)
	}

	// Update server state of the task, by calling the RPC NotifyMapComplete
	mapTask.Status = Finished
	notifyCompleteReply := NotifyCompleteReply{}
	call("Coordinator.NotifyMapComplete", &mapTask, &notifyCompleteReply)
}

func doReduce(reduceTask *ReduceTask, reducef func(string, []string) string) {
	// Load combined KV pairs from all map tasks for the given reduce task (with some particular reduceIndex)
	kvIntermediate := []KeyValue{}
	for m := 0; m < len(reduceTask.InputFiles); m++ {
		file, err := os.Open(reduceTask.InputFiles[m])
		if err != nil {
			log.Fatalf("cannot open %v", reduceTask.InputFiles[m])
		}
		dec := json.NewDecoder(file)
		for {
			var kv KeyValue
			if err := dec.Decode(&kv); err != nil {
				break
			}
			kvIntermediate = append(kvIntermediate, kv)
		}
		file.Close()
	}

	// note that this list kvIntermediate may have multiple entries for the same key,
	// because different map tasks may have produced the same key
	// eg:- for some reduceIndex 'r', mr-0-r and mr-1-r may have the same key 'k' for the
	// two input files 0 and 1

	// Sort key-value pairs by key
	sort.Slice(kvIntermediate, func(i, j int) bool {
		return kvIntermediate[i].Key < kvIntermediate[j].Key
	})

	// Create output file
	oname := fmt.Sprintf("mr-out-%d", reduceTask.Index)
	ofile, _ := os.CreateTemp("", oname)

	// Apply reduce function
	i := 0
	for i < len(kvIntermediate) {
		key := kvIntermediate[i].Key
		values := []string{}
		for i < len(kvIntermediate) && kvIntermediate[i].Key == key {
			values = append(values, kvIntermediate[i].Value)
			i++
		}
		output := reducef(key, values)
		fmt.Fprintf(ofile, "%v %v\n", key, output)
	}

	// Close output file
	ofile.Close()

	// Rename output file
	os.Rename(ofile.Name(), oname)

	// Update task status
	reduceTask.Status = Finished
	notifyCompleteReply := NotifyCompleteReply{}
	call("Coordinator.NotifyReduceComplete", &reduceTask, &notifyCompleteReply)
}

// send an RPC request to the coordinator, wait for the response.
// usually returns true.
// returns false if something goes wrong.
func call(rpcname string, args interface{}, reply interface{}) bool {
	// c, err := rpc.DialHTTP("tcp", "127.0.0.1"+":1234")
	c, err := rpc.DialHTTP("unix", coordSockName)
	if err != nil {
		log.Fatal("dialing:", err)
	}
	defer c.Close()

	if err := c.Call(rpcname, args, reply); err == nil {
		return true
	}
	log.Printf("%d: call failed err %v", os.Getpid(), err)
	return false
}
