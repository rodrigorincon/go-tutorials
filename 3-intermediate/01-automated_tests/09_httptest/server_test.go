package some_package

import(
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

// testing servers with httptest: a handler is just a function, so we call it directly with a fake request and
// a fake response. No server is started and no port is used
func TestGetUserHandler(t *testing.T){
	tests := []struct{
		name string
		method string
		id string
		url string
		expectedStatus int
	}{
		{"valid user", http.MethodGet, "1", "/users?id=1", http.StatusOK},
		{"id not a int", http.MethodGet, "bla", "/users?id=bla", http.StatusOK},
		{"missing id", http.MethodGet, "", "/users", http.StatusBadRequest},
		{"id doesnt filled", http.MethodGet, "", "/users?id=", http.StatusBadRequest},
		{"wrong method", http.MethodPost, "1", "/users?id=1", http.StatusMethodNotAllowed},
	}

	for _, tt := range(tests) {
		t.Run(tt.name, func(t *testing.T){
			// use httptest to test to fake a real external service call
			req := httptest.NewRequest(tt.method, tt.url, nil) // the last param is the request body
			resp := httptest.NewRecorder() // it's a http.ResponseWriter that records what was written

			GetUserHandler(resp, req) // our function to be tested

			if( resp.Code != tt.expectedStatus ){
				t.Errorf("status = %d, expected %d", resp.Code, tt.expectedStatus)
			}

			got := resp.Header().Get("Content-Type")
			// test success scenarios
			if(tt.expectedStatus == http.StatusOK){
				if(got != "application/json"){
					t.Errorf("Content-Type = %q, expected application/json", got)
				}

				var user User
				err := json.NewDecoder(resp.Body).Decode(&user)
				if err != nil {
					t.Fatalf("invalid json: %v", err)
				}

				expected := User{Id: tt.id, Name: "jhon"}
				if( user != expected ){
					t.Errorf("user = %+v, expected %+v", user, expected)
				}
			}
		})
	}
}
