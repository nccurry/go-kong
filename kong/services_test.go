package kong

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"testing"
)

func TestServicesService_Get(t *testing.T) {
	stubSetup()
	defer stubTeardown()

	mux.HandleFunc("/services/orders", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `{"id":"s","name":"orders","created_at":10,"updated_at":11,
			"protocol":"https","host":"orders.example.org","port":443,"path":"/v1",
			"retries":0,"connect_timeout":100,"write_timeout":200,"read_timeout":300}`)
	})

	got, resp, err := client.Services.Get("orders")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	port, retries, connect, write, read := 443, 0, 100, 200, 300
	want := &Service{
		ID: "s", Name: "orders", CreatedAt: 10, UpdatedAt: 11,
		Protocol: "https", Host: "orders.example.org", Port: &port, Path: "/v1",
		Retries: &retries, ConnectTimeout: &connect, WriteTimeout: &write, ReadTimeout: &read,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Services.Get returned %+v, want %+v", got, want)
	}
}

func TestServicesService_GetAll(t *testing.T) {
	stubSetup()
	defer stubTeardown()

	mux.HandleFunc("/services", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testFormValues(t, r, values{"size": "1", "offset": "a+/="})
		fmt.Fprint(w, `{"data":[{"id":"s","name":null,"path":null}],"next":"/services?offset=b","offset":"b"}`)
	})

	page, resp, err := client.Services.GetAll(&ServicesGetAllOptions{Size: 1, Offset: "a+/="})
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	want := &Services{Data: []*Service{{ID: "s"}}, Next: "/services?offset=b", Offset: "b"}
	if !reflect.DeepEqual(page, want) {
		t.Errorf("Services.GetAll returned %+v, want %+v", page, want)
	}
}

// Compare wire JSON independently of Go field order and struct tags.
func testResourceWrite(t *testing.T, method, path, body string, call func() (*http.Response, error)) {
	stubSetup()
	defer stubTeardown()

	status := map[string]int{"POST": 201, "PATCH": 200, "DELETE": 204}[method]
	mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, method)
		if body != "" {
			testHeader(t, r, "Content-Type", "application/json")
			var got, want interface{}
			if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
				t.Error(err)
			}
			if err := json.Unmarshal([]byte(body), &want); err != nil {
				t.Error(err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("%s %s sent %v, want %v", method, path, got, want)
			}
		} else {
			testBody(t, r, "")
		}
		w.WriteHeader(status)
		if status != http.StatusNoContent {
			fmt.Fprint(w, `{"id":"returned-id"}`)
		}
	})

	resp, err := call()
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != status {
		t.Errorf("%s %s returned %d, want %d", method, path, resp.StatusCode, status)
	}
	if status != http.StatusNoContent {
		var result struct{ ID string }
		if err := json.NewDecoder(resp.Body).Decode(&result); err != nil || result.ID != "returned-id" {
			t.Errorf("%s %s response body unavailable: %v, %v", method, path, result, err)
		}
	}
}

func TestServicesService_Write(t *testing.T) {
	testResourceWrite(t, "POST", "/services", `{"name":"orders","url":"https://orders.example.org/v1"}`,
		func() (*http.Response, error) {
			return client.Services.Post(&Service{Name: "orders", URL: "https://orders.example.org/v1"})
		})

	zero := 0
	testResourceWrite(t, "PATCH", "/services/orders", `{"name":"orders","retries":0,"read_timeout":0}`,
		func() (*http.Response, error) {
			return client.Services.Patch(&Service{Name: "orders", Retries: &zero, ReadTimeout: &zero})
		})

	input := &Service{ID: "s", Name: "renamed", CreatedAt: 1, UpdatedAt: 2}
	testResourceWrite(t, "PATCH", "/services/s", `{"name":"renamed"}`,
		func() (*http.Response, error) { return client.Services.Patch(input) })
	if input.ID != "s" || input.CreatedAt != 1 || input.UpdatedAt != 2 {
		t.Errorf("Services.Patch changed its argument: %+v", input)
	}

	testResourceWrite(t, "DELETE", "/services/s", "",
		func() (*http.Response, error) { return client.Services.Delete("s") })
}

func TestServicesService_Errors(t *testing.T) {
	stubSetup()
	defer stubTeardown()

	mux.HandleFunc("/services/missing", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		fmt.Fprint(w, `{"message":"not found"}`)
	})
	item, resp, err := client.Services.Get("missing")
	if _, ok := err.(*NotFoundError); !ok || item != nil || resp == nil || resp.StatusCode != 404 {
		t.Fatalf("Services.Get returned %v, %v, %v", item, resp, err)
	}
	resp.Body.Close()

	for _, input := range []*Service{nil, {}, {Name: ".."}, {ID: "a/b"}} {
		if resp, err := client.Services.Patch(input); err == nil || resp != nil {
			t.Errorf("Services.Patch(%+v) should fail before sending a request", input)
		}
	}
}
