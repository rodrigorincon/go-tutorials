package some_package

import(
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// client of an external API. To test BaseURL can't be a fixed value, because we need to change it to point the fake server
type UserClient struct{
	BaseURL string
	HTTPClient *http.Client
}

func NewUserClient(baseURL string)*UserClient{
	return &UserClient{
		BaseURL: baseURL,
		HTTPClient: &http.Client{Timeout: 5 * time.Second}, // the default client has no timeout!
	}
}

// function to be tested
func (uc *UserClient) FetchUser(id string)(*User, error){
	resp, err := uc.HTTPClient.Get(uc.BaseURL + "/users?id=" + url.QueryEscape(id))
	if( err != nil ){
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close() // need to close response object. Internally the response body is threated like a file

	if( resp.StatusCode != http.StatusOK ){
		return nil, fmt.Errorf("unexpected status: %d", resp.StatusCode)
	}

	var user User
	err = json.NewDecoder(resp.Body).Decode(&user)
	if err != nil {
		return nil, fmt.Errorf("invalid json body: %w", err)
	}
	return &user, nil
}
