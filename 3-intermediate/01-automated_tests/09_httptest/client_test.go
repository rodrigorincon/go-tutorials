package some_package

import(
	"net/http"
	"net/http/httptest"
	"testing"
)

// testing client-server communication with httptest: 
// httptest.NewServer starts a real server in localhost, in a random free port, that pretends to be the external API. 
// So we can simulate situations that are hard to get from the real one
func TestFetchUser(t *testing.T){
	tests := []struct{
		name string
		status int
		body string
		expectedName string
		expectedErr bool
	}{
		{name: "success", status: http.StatusOK, body: `{"id":"1","name":"mary"}`, expectedName: "mary"},
		{name: "user not found", status: http.StatusNotFound, expectedErr: true},
		{name: "api is broken", status: http.StatusInternalServerError, expectedErr: true},
		{name: "invalid json", status: http.StatusOK, body: `{"id":`, expectedErr: true},
	}

	for _, tt := range(tests) {
		t.Run(tt.name, func(t *testing.T){
			fakeServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request){
				// create a fake server that returns the specified http code and body
				w.WriteHeader(tt.status)
				w.Write([]byte(tt.body))
			}))
			defer fakeServer.Close() // stop the server in the end, releasing the port

			client := NewUserClient(fakeServer.URL) // our client method in client.go
			user, err := client.FetchUser("1")
			if( tt.expectedErr && err == nil ){
        t.Fatal("expected an error but no error was returned (nil)")
			}
			if( !tt.expectedErr && err != nil ){
				t.Fatalf("unexpected error: %v", err)
			}

			// user is nil here, there is nothing more to check
			if( tt.expectedErr ){ return }

			if( user.Name != tt.expectedName ){
				t.Errorf("name = %q, expected %q", user.Name, tt.expectedName)
			}
		})
	}
}

// simulating the API offline: close the server before the request
func TestFetchUserServerOffline(t *testing.T){
	fakeServer := httptest.NewServer(http.HandlerFunc(GetUserHandler))
	fakeServer.Close()

	_, err := NewUserClient(fakeServer.URL).FetchUser("1")
	if( err == nil ){
		t.Error("expected an error when the server is offline")
	}
}
