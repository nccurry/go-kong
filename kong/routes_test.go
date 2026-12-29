package kong

import (
	"fmt"
	"net/http"
	"reflect"
	"testing"
)

func TestRoutesService_Get(t *testing.T) {
	stubSetup()
	defer stubTeardown()

	mux.HandleFunc("/routes/r", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `{"id":"r","created_at":10,"updated_at":11,"service":{"id":"s"},
			"protocols":["https"],"methods":["GET"],"hosts":["example.org"],"paths":["/orders"],
			"regex_priority":0,"strip_path":false,"preserve_host":true}`)
	})

	got, resp, err := client.Routes.Get("r")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	priority, strip, preserve := 0, false, true
	want := &Route{
		ID: "r", CreatedAt: 10, UpdatedAt: 11, Service: &ServiceReference{ID: "s"},
		Protocols: []string{"https"}, Methods: []string{"GET"},
		Hosts: []string{"example.org"}, Paths: []string{"/orders"},
		RegexPriority: &priority, StripPath: &strip, PreserveHost: &preserve,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Routes.Get returned %+v, want %+v", got, want)
	}
}

func TestRoutesService_GetAll(t *testing.T) {
	stubSetup()
	defer stubTeardown()

	mux.HandleFunc("/routes", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testFormValues(t, r, values{})
		fmt.Fprint(w, `{"data":[],"next":null}`)
	})
	mux.HandleFunc("/services/orders/routes", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		testFormValues(t, r, values{"size": "2", "offset": "a+/="})
		fmt.Fprint(w, `{"data":[{"id":"r","service":{"id":"s"}}],"next":"/services/orders/routes?offset=b","offset":"b"}`)
	})

	page, resp, err := client.Routes.GetAll(nil)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if len(page.Data) != 0 || page.Next != "" || page.Offset != "" {
		t.Errorf("Routes.GetAll returned %+v, want an empty last page", page)
	}

	page, resp, err = client.Services.Routes.GetAll("orders", &RoutesGetAllOptions{Size: 2, Offset: "a+/="})
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	want := &Routes{
		Data: []*Route{{ID: "r", Service: &ServiceReference{ID: "s"}}},
		Next: "/services/orders/routes?offset=b", Offset: "b",
	}
	if !reflect.DeepEqual(page, want) {
		t.Errorf("Services.Routes.GetAll returned %+v, want %+v", page, want)
	}
}

func TestRoutesService_Write(t *testing.T) {
	testResourceWrite(t, "POST", "/routes", `{"paths":["/orders"],"service":{"id":"s"}}`,
		func() (*http.Response, error) {
			return client.Routes.Post(&Route{Paths: []string{"/orders"}, Service: &ServiceReference{ID: "s"}})
		})

	testResourceWrite(t, "POST", "/services/orders/routes", `{"hosts":["orders.example.org"]}`,
		func() (*http.Response, error) {
			return client.Services.Routes.Post("orders", &Route{Hosts: []string{"orders.example.org"}})
		})

	zero, off := 0, false
	input := &Route{ID: "r", CreatedAt: 1, UpdatedAt: 2, RegexPriority: &zero, StripPath: &off, PreserveHost: &off}
	testResourceWrite(t, "PATCH", "/routes/r", `{"strip_path":false,"preserve_host":false,"regex_priority":0}`,
		func() (*http.Response, error) { return client.Routes.Patch(input) })
	if input.ID != "r" || input.CreatedAt != 1 || input.UpdatedAt != 2 {
		t.Errorf("Routes.Patch changed its argument: %+v", input)
	}

	testResourceWrite(t, "DELETE", "/routes/r", "",
		func() (*http.Response, error) { return client.Routes.Delete("r") })
}

func TestRoutesService_AssociatedService(t *testing.T) {
	testResourceWrite(t, "PATCH", "/routes/r/service", `{"host":"new.example.org"}`,
		func() (*http.Response, error) {
			return client.Routes.PatchService("r", &Service{Host: "new.example.org"})
		})

	stubSetup()
	defer stubTeardown()
	mux.HandleFunc("/routes/r/service", func(w http.ResponseWriter, r *http.Request) {
		testMethod(t, r, "GET")
		fmt.Fprint(w, `{"id":"s","host":"new.example.org"}`)
	})
	item, resp, err := client.Routes.GetService("r")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if item.ID != "s" || item.Host != "new.example.org" {
		t.Errorf("Routes.GetService returned %+v", item)
	}
}

func TestRoutesService_Errors(t *testing.T) {
	stubSetup()
	defer stubTeardown()

	mux.HandleFunc("/routes", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"data":`)
	})
	page, resp, err := client.Routes.GetAll(nil)
	if err == nil || page != nil || resp == nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("Routes.GetAll returned %v, %v, %v", page, resp, err)
	}
	resp.Body.Close()

	for _, input := range []*Route{nil, {}, {ID: "a?b"}, {ID: "%2F"}} {
		if resp, err := client.Routes.Patch(input); err == nil || resp != nil {
			t.Errorf("Routes.Patch(%+v) should fail before sending a request", input)
		}
	}
}
