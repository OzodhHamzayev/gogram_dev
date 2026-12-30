package chat

import "net/http"


func SearchUser(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")

}