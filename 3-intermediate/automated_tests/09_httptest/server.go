package some_package

import(
	"encoding/json"
	"net/http"
)

type User struct{
	Id string `json:"id"`
	Name string `json:"name"`
}

// API: GET /users?id=1
func GetUserHandler(w http.ResponseWriter, r *http.Request){
	if( r.Method != http.MethodGet ){
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	id := r.URL.Query().Get("id")
	if( id == "" ){
		http.Error(w, "id is required", http.StatusBadRequest)
		return
	}

	// let's imagine here we have a database search
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(User{Id: id, Name: "jhon"})
}
