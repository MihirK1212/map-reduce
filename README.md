# MapReduce 

- based/derived from the  MIT 6.5840 lab

## How it works

- `src/main/mrcoordinator.go` is the starting point for the coordinator loop
- it calls `MakeCoordinator`, and then keeps checking `Done` to see if `MapReduce` task has completed

- the core coordinator logic is in `core/coordinator.go`
- inside this, the coordinator keeps track of all Map and Reduce tasks. Initially, all tasks are in 'Unassigned' state
- the workers will make request RPC calls to the coordinator and coordinator will hand over tasks to the worker that has requested

- similarly, `src/main/mrworker.go` is the starting point for the worker loop
- it loads the word count plugin (`src/apps/wc.go` containing the map and reduce functions) and passes them on to the core worker logic 

- the core worker logic is present in `src/core/worker.go`
- the worker sends RPC requests to the coordinator and then handles them accordingly


## Build

From the repo root:

```bash
make mr-build
```

## Run tests 

```bash
make mr
```

Runs the full suite under the race detector (~2 minutes). One test only:

```bash
make RUN="-run TestWc" mr
```

## Manual run (word count)

- run from the repo root 
- working dir will change to .run after the first commands
- map/reduce artifacts are written to the **current directory**.

```bash
make mr-build
mkdir -p .run && cd .run
SOCK=sock123

# start coordinator
../src/main/mrcoordinator "$SOCK" ../src/io/pg*.txt

# start workers in different terminal
../src/main/mrworker ../src/apps/wc.so "$SOCK"
```

## Teardown

run this in your run (.run) directory:

```bash
rm -f mr-[0-9]*-[0-9]* mr-out-[0-9]* mr-*
rm -f "$SOCK"   
rmdir .run 2>/dev/null || rm -rf .run
```

Rebuild artifacts (optional):

```bash
rm -f src/main/mrcoordinator src/main/mrworker src/main/mrsequential src/apps/*.so
```

