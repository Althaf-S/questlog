// Package questlog is a simple engine to manage sequence of steps of a process and record as events.
//
// questlog appends each step in an append only log and in case of restarts, the whole steps will replay from the start and 
// appends only the logs for steps where no row exists and skips the others. Engine makes sure that one step that succeeded never 
// runs again. In case of retry the same step runs again with logs appended and there is provision to go back to any named 
// checkpoint (marker between steps).
package questlog
