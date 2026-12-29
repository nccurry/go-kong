package kong

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
)

// ServicesService handles Kong's /services resource.
type ServicesService struct {
	*service
	Routes *ServicesRoutesService
}

// Service describes an upstream application in Kong 0.13.
// URL is a write-only shorthand for Protocol, Host, Port and Path.
// A nil numeric field leaves the server default or existing value unchanged.
type Service struct {
	ID             string `json:"id,omitempty"`
	CreatedAt      int64  `json:"created_at,omitempty"`
	UpdatedAt      int64  `json:"updated_at,omitempty"`
	Name           string `json:"name,omitempty"`
	URL            string `json:"url,omitempty"`
	Protocol       string `json:"protocol,omitempty"`
	Host           string `json:"host,omitempty"`
	Port           *int   `json:"port,omitempty"`
	Path           string `json:"path,omitempty"`
	Retries        *int   `json:"retries,omitempty"`
	ConnectTimeout *int   `json:"connect_timeout,omitempty"`
	WriteTimeout   *int   `json:"write_timeout,omitempty"`
	ReadTimeout    *int   `json:"read_timeout,omitempty"`
}

// Services is one page of services returned by Kong.
type Services struct {
	Data   []*Service `json:"data,omitempty"`
	Next   string     `json:"next,omitempty"`
	Offset string     `json:"offset,omitempty"`
}

// ServicesGetAllOptions selects a page of services.
type ServicesGetAllOptions struct {
	Size   int    `url:"size,omitempty"`
	Offset string `url:"offset,omitempty"`
}

// entityPath keeps service names and route IDs in a single path segment.
// An empty or relative identifier must never target the collection itself.
func entityPath(collection, id string) (string, error) {
	if id == "" || id == "." || id == ".." || strings.ContainsAny(id, "/?#%") {
		return "", fmt.Errorf("invalid identifier for %s: %q", collection, id)
	}
	return collection + "/" + id, nil
}

func (s *service) request(method, path string, body, result interface{}) (*http.Response, error) {
	req, err := s.client.NewRequest(method, path, body)
	if err != nil {
		return nil, err
	}
	return s.client.Do(req, result)
}

// GetAll lists services (GET /services).
func (s *ServicesService) GetAll(opt *ServicesGetAllOptions) (*Services, *http.Response, error) {
	path, err := addOptions("services", opt)
	if err != nil {
		return nil, nil, err
	}
	page := new(Services)
	resp, err := s.request("GET", path, nil, page)
	if err != nil {
		return nil, resp, err
	}
	return page, resp, nil
}

// Get retrieves a service by name or ID (GET /services/{service}).
func (s *ServicesService) Get(nameOrID string) (*Service, *http.Response, error) {
	path, err := entityPath("services", nameOrID)
	if err != nil {
		return nil, nil, err
	}
	return s.getService(path)
}

func (s *service) getService(path string) (*Service, *http.Response, error) {
	item := new(Service)
	resp, err := s.request("GET", path, nil, item)
	if err != nil {
		return nil, resp, err
	}
	return item, resp, nil
}

// Post creates a service (POST /services).
func (s *ServicesService) Post(item *Service) (*http.Response, error) {
	return s.request("POST", "services", item, nil)
}

// Patch updates a service (PATCH /services/{service}). When both ID and
// Name are supplied, the ID selects the service and Name can rename it.
func (s *ServicesService) Patch(item *Service) (*http.Response, error) {
	if item == nil {
		return nil, errors.New("service is required")
	}
	id := item.ID
	if id == "" {
		id = item.Name
	}
	path, err := entityPath("services", id)
	if err != nil {
		return nil, err
	}
	return s.patchService(path, item)
}

func (s *service) patchService(path string, item *Service) (*http.Response, error) {
	if item == nil {
		return nil, errors.New("service is required")
	}
	changes := *item
	changes.ID, changes.CreatedAt, changes.UpdatedAt = "", 0, 0
	return s.request("PATCH", path, &changes, nil)
}

// Delete removes a service by name or ID (DELETE /services/{service}).
func (s *ServicesService) Delete(nameOrID string) (*http.Response, error) {
	path, err := entityPath("services", nameOrID)
	if err != nil {
		return nil, err
	}
	return s.request("DELETE", path, nil, nil)
}

// ServicesRoutesService handles the routes attached to a particular service.
type ServicesRoutesService struct {
	*service
}

// GetAll lists a service's routes (GET /services/{service}/routes).
func (s *ServicesRoutesService) GetAll(nameOrID string, opt *RoutesGetAllOptions) (*Routes, *http.Response, error) {
	path, err := entityPath("services", nameOrID)
	if err != nil {
		return nil, nil, err
	}
	return s.getRoutes(path+"/routes", opt)
}

// Post creates a route for a service (POST /services/{service}/routes).
// Kong takes the service from the URL, so Route.Service can be omitted.
func (s *ServicesRoutesService) Post(nameOrID string, route *Route) (*http.Response, error) {
	path, err := entityPath("services", nameOrID)
	if err != nil {
		return nil, err
	}
	return s.request("POST", path+"/routes", route, nil)
}
