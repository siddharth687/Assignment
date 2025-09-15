package main

import (
	"encoding/json"
	"log"
	"net/http"
)

type GraphData struct {
	edges [][]string `json:"edges"`
	start string     `json:"start"`
	end   string     `json:"end"`
}
type GraphResponse struct{
	GraphPaths [][]string `json:"graphpaths"`
 }
func dfs(graph map[string][]string, cur_node, end string, paths []string, ans *[][]string, visited map[string]bool){
	paths = append(paths, cur_node)
	if cur_node==end{
		*ans = append(*ans, append([]string{}, paths...))
		return
	}

	for _, it:= range graph[cur_node]{
		if(!visited[it]){
			dfs(graph, it, end,paths,ans, visited)
		}
	}
}

func findPath(w http.ResponseWriter, r *http.Request) {
	var data GraphData
	err := json.NewDecoder(r.Body).Decode(&data)
	if err != nil {
		log.Fatal("Invalid data")
		return
	}
	graph := make(map[string][]string)
	for _, it:= range data.edges{
		graph[it[0]] = append(graph[it[0]], it[1])
	}

	var ans [][]string
	dfs(graph,data.start, data.end, []string{}, &ans, map[string]bool{})
	resp := GraphResponse{
		Paths: ans
	}
	w.Header().Set("Content-Type", "application/json")
	err := json.NewEncoder(w).Encode(resp)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}


}

func main() {

	http.HandleFunc("/find-paths", findPath)
	http.ListenAndServe(":8080", nil)
}
