package handlers

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/BryanMwangi/pine"
	"github.com/tabibumrs/tabibu-server/modules/persons/models"
	"github.com/tabibumrs/tabibu-server/modules/persons/repo"
	"github.com/tabibumrs/tabibu-server/pkg/apierr"
	"github.com/tabibumrs/tabibu-server/pkg/listquery"
)

type createAddressRequest struct {
	Preferred    bool    `json:"preferred"`
	AddressLine1 string  `json:"address_line_1"`
	AddressLine2 string  `json:"address_line_2"`
	Village      string  `json:"village"`
	SubLocation  string  `json:"sub_location"`
	Location     string  `json:"location"`
	Ward         string  `json:"ward"`
	SubCounty    string  `json:"sub_county"`
	County       string  `json:"county"`
	City         string  `json:"city"`
	PostalCode   string  `json:"postal_code"`
	Country      string  `json:"country"`
	Latitude     float64 `json:"latitude"`
	Longitude    float64 `json:"longitude"`
}

// CreateAddress handles POST /persons/:id/address — journey §1b home address,
// a distinct route from core demographics per the "don't cram" instruction.
// All fields are optional per the journey doc.
func (h *Handler) CreateAddress(c *pine.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return h.Error(c, apierr.CodeIDRequired)
	}
	if _, err := h.repo.GetPerson(c.Context(), id); err != nil {
		return h.Error(c, apierr.CodePersonNotFound)
	}

	req := new(createAddressRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}

	addr := models.PersonAddress{
		Preferred: req.Preferred,
		Country:   req.Country,
	}
	if req.AddressLine1 != "" {
		addr.AddressLine1 = &req.AddressLine1
	}
	if req.AddressLine2 != "" {
		addr.AddressLine2 = &req.AddressLine2
	}
	if req.Village != "" {
		addr.Village = &req.Village
	}
	if req.SubLocation != "" {
		addr.SubLocation = &req.SubLocation
	}
	if req.Location != "" {
		addr.Location = &req.Location
	}
	if req.Ward != "" {
		addr.Ward = &req.Ward
	}
	if req.SubCounty != "" {
		addr.SubCounty = &req.SubCounty
	}
	if req.County != "" {
		addr.County = &req.County
	}
	if req.City != "" {
		addr.City = &req.City
	}
	if req.PostalCode != "" {
		addr.PostalCode = &req.PostalCode
	}
	if req.Latitude != 0 {
		addr.Latitude = &req.Latitude
	}
	if req.Longitude != 0 {
		addr.Longitude = &req.Longitude
	}

	created, err := h.repo.CreatePersonAddress(c.Context(), id, addr)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.Status(http.StatusCreated).JSON(created)
}

type updateAddressRequest struct {
	Preferred    *bool    `json:"preferred"`
	AddressLine1 *string  `json:"address_line_1"`
	AddressLine2 *string  `json:"address_line_2"`
	Village      *string  `json:"village"`
	SubLocation  *string  `json:"sub_location"`
	Location     *string  `json:"location"`
	Ward         *string  `json:"ward"`
	SubCounty    *string  `json:"sub_county"`
	County       *string  `json:"county"`
	City         *string  `json:"city"`
	PostalCode   *string  `json:"postal_code"`
	Country      *string  `json:"country"`
	Latitude     *float64 `json:"latitude"`
	Longitude    *float64 `json:"longitude"`
}

// UpdateAddress handles PUT /persons/:id/address/:addressId.
func (h *Handler) UpdateAddress(c *pine.Ctx) error {
	addressID, err := strconv.ParseInt(c.Params("addressId"), 10, 64)
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}

	req := new(updateAddressRequest)
	if err := c.BindJSON(req); err != nil {
		return h.Error(c, apierr.CodeInvalidRequestBody)
	}

	addr, err := h.repo.UpdateAddress(c.Context(), addressID, models.UpdateAddressRequest{
		Preferred:    req.Preferred,
		AddressLine1: req.AddressLine1,
		AddressLine2: req.AddressLine2,
		Village:      req.Village,
		SubLocation:  req.SubLocation,
		Location:     req.Location,
		Ward:         req.Ward,
		SubCounty:    req.SubCounty,
		County:       req.County,
		City:         req.City,
		PostalCode:   req.PostalCode,
		Country:      req.Country,
		Latitude:     req.Latitude,
		Longitude:    req.Longitude,
	})
	if err != nil {
		if errors.Is(err, repo.ErrAddressNotFound) {
			return h.Error(c, apierr.CodeAddressNotFound)
		}
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(listquery.NewData(addr))
}

func (h *Handler) ListAddresses(c *pine.Ctx) error {
	id := c.Params("id")
	if id == "" {
		return h.Error(c, apierr.CodeIDRequired)
	}
	p, err := listquery.ParseParams(c, []string{"id"}, "id", listquery.OrderAsc)
	if err != nil {
		return err
	}
	page, err := h.repo.ListPersonAddresses(c.Context(), id, p)
	if err != nil {
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.JSON(page)
}

// VoidAddress handles DELETE /persons/:id/address/:addressId.
func (h *Handler) VoidAddress(c *pine.Ctx) error {
	addressID, err := strconv.ParseInt(c.Params("addressId"), 10, 64)
	if err != nil {
		return h.Error(c, apierr.CodeIDRequired)
	}
	if err := h.repo.VoidPersonAddress(c.Context(), addressID); err != nil {
		if errors.Is(err, repo.ErrAddressNotFound) {
			return h.Error(c, apierr.CodeAddressNotFound)
		}
		return h.Error(c, apierr.CodeInternal, err)
	}
	return c.SendStatus(http.StatusNoContent)
}
