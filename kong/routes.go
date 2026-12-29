package kong

import (
	"errors"
	"net/http"
)

// RoutesService handles Kong's /routes resource.
type RoutesService struct {
	*service
}

// ServiceReference is the service ID embedded in a Kong route.
type ServiceReference struct {
	ID string `json:"id"`
}

// Route describes a rule that matches incoming requests to a service.
// When creating a route, specify at least one of Methods, Hosts or Paths.
// Use pointers to send false or zero explicitly in a partial update.
type Route struct {
	ID            string            `json:"id,omitempty"`
	CreatedAt     int64             `json:"created_at,omitempty"`
	UpdatedAt     int64             `json:"updated_at,omitempty"`
	Protocols     []string          `json:"protocols,omitempty"`
	Methods       []string          `json:"methods,omitempty"`
	Hosts         []string          `json:"hosts,omitempty"`
	Paths         []string          `json:"paths,omitempty"`
	RegexPriority *int              `json:"regex_priority,omitempty"`
	StripPath     *bool             `json:"strip_path,omitempty"`
	PreserveHost  *bool             `json:"preserve_host,omitempty"`
	Service       *ServiceReference `json:"service,omitempty"`
}

// Routes is one page of routes returned by Kong.
type Routes struct {
	Data   []*Route `json:"data,omitempty"`
	Next   string   `json:"next,omitempty"`
	Offset string   `json:"offset,omitempty"`
}

// RoutesGetAllOptions selects a page of routes.
type RoutesGetAllOptions struct {
	Size   int    `url:"size,omitempty"`
	Offset string `url:"offset,omitempty"`
}

// GetAll lists routes (GET /routes).
func (s *RoutesService) GetAll(opt *RoutesGetAllOptions) (*Routes, *http.Response, error) {
	return s.getRoutes("routes", opt)
}

func (s *service) getRoutes(path string, opt *RoutesGetAllOptions) (*Routes, *http.Response, error) {
	path, err := addOptions(path, opt)
	if err != nil {
		return nil, nil, err
	}
	page := new(Routes)
	resp, err := s.request("GET", path, nil, page)
	if err != nil {
		return nil, resp, err
	}
	return page, resp, nil
}

// Get retrieves a route by ID (GET /routes/{id}).
func (s *RoutesService) Get(id string) (*Route, *http.Response, error) {
	path, err := entityPath("routes", id)
	if err != nil {
		return nil, nil, err
	}
	route := new(Route)
	resp, err := s.request("GET", path, nil, route)
	if err != nil {
		return nil, resp, err
	}
	return route, resp, nil
}

// Post creates a route (POST /routes). Set Route.Service to the service ID
// or use Services.Routes.Post to create a route under a service name.
func (s *RoutesService) Post(route *Route) (*http.Response, error) {
	return s.request("POST", "routes", route, nil)
}

// Patch updates a route using its ID (PATCH /routes/{id}).
func (s *RoutesService) Patch(route *Route) (*http.Response, error) {
	if route == nil {
		return nil, errors.New("route is required")
	}
	path, err := entityPath("routes", route.ID)
	if err != nil {
		return nil, err
	}
	changes := *route
	changes.ID, changes.CreatedAt, changes.UpdatedAt = "", 0, 0
	return s.request("PATCH", path, &changes, nil)
}

// Delete removes a route by ID (DELETE /routes/{id}).
func (s *RoutesService) Delete(id string) (*http.Response, error) {
	path, err := entityPath("routes", id)
	if err != nil {
		return nil, err
	}
	return s.request("DELETE", path, nil, nil)
}

// GetService retrieves the service of a route (GET /routes/{id}/service).
func (s *RoutesService) GetService(id string) (*Service, *http.Response, error) {
	path, err := entityPath("routes", id)
	if err != nil {
		return nil, nil, err
	}
	return s.getService(path + "/service")
}

// PatchService updates the service of a route (PATCH /routes/{id}/service).
// To associate a different service with a route, use Patch instead.
func (s *RoutesService) PatchService(id string, item *Service) (*http.Response, error) {
	path, err := entityPath("routes", id)
	if err != nil {
		return nil, err
	}
	return s.patchService(path+"/service", item)
}
