package api

import (
	"fmt"
	"time"

	"github.com/Cognition-Partner-Workshops/petclinic-rest-api/go/internal/model"
	"github.com/Cognition-Partner-Workshops/petclinic-rest-api/go/internal/validate"
)

// ---- request DTOs (the generated *Dto / *FieldsDto classes) and their Bean Validation rules ----

var (
	firstNamePattern = validate.MustPattern(`^[\p{L}]+([ '-][\p{L}]+){0,2}$`)
	lastNamePattern  = validate.MustPattern(`^[\p{L}]+([ '-][\p{L}]+){0,2}\.?$`)
	digitsPattern    = validate.MustPattern(`^[0-9]*$`)
)

// reader collects the first decoding error so parse functions stay linear.
type reader struct {
	o   object
	err error
}

func (r *reader) text(k string) *string {
	v, err := r.o.text(k)
	r.keep(err)
	return v
}
func (r *reader) integer(k string) *int {
	v, err := r.o.integer(k)
	r.keep(err)
	return v
}
func (r *reader) boolean(k string) *bool {
	v, err := r.o.boolean(k)
	r.keep(err)
	return v
}
func (r *reader) date(k string) *time.Time {
	v, err := r.o.date(k)
	r.keep(err)
	return v
}
func (r *reader) object(k string) object {
	v, err := r.o.object(k)
	r.keep(err)
	return v
}
func (r *reader) objects(k string) []object {
	v, err := r.o.objects(k)
	r.keep(err)
	return v
}
func (r *reader) keep(err error) {
	if r.err == nil {
		r.err = err
	}
}

type ownerFieldsIn struct{ FirstName, LastName, Address, City, Telephone *string }

func parseOwnerFields(o object) (ownerFieldsIn, error) {
	r := reader{o: o}
	in := ownerFieldsIn{r.text("firstName"), r.text("lastName"), r.text("address"), r.text("city"), r.text("telephone")}
	return in, r.err
}

func (in ownerFieldsIn) validate(v *validate.Validator) {
	personNames(v, "", in.FirstName, in.LastName)
	v.NotNull("address", in.Address == nil)
	v.Size("address", in.Address, 1, 255)
	v.NotNull("city", in.City == nil)
	v.Size("city", in.City, 1, 80)
	v.NotNull("telephone", in.Telephone == nil)
	v.Size("telephone", in.Telephone, 1, 20)
	v.Match("telephone", in.Telephone, digitsPattern)
}

func (in ownerFieldsIn) model() model.Owner {
	return model.Owner{FirstName: str(in.FirstName), LastName: str(in.LastName), Address: str(in.Address), City: str(in.City), Telephone: str(in.Telephone)}
}

func personNames(v *validate.Validator, prefix string, first, last *string) {
	v.NotNull(prefix+"firstName", first == nil)
	v.Size(prefix+"firstName", first, 1, 30)
	v.Match(prefix+"firstName", first, firstNamePattern)
	v.NotNull(prefix+"lastName", last == nil)
	v.Size(prefix+"lastName", last, 1, 30)
	v.Match(prefix+"lastName", last, lastNamePattern)
}

// petTypeIn is PetTypeDto (id required) or PetTypeFieldsDto (name only).
type petTypeIn struct {
	ID   *int
	Name *string
}

func parsePetType(o object) (petTypeIn, error) {
	r := reader{o: o}
	in := petTypeIn{r.integer("id"), r.text("name")}
	return in, r.err
}

func (in petTypeIn) validate(v *validate.Validator, prefix string, withID bool) {
	if withID {
		v.NotNull(prefix+"id", in.ID == nil)
		v.Min(prefix+"id", in.ID, 0)
	}
	v.NotNull(prefix+"name", in.Name == nil)
	v.Size(prefix+"name", in.Name, 1, 80)
}

type petFieldsIn struct {
	Name      *string
	BirthDate *time.Time
	Type      *petTypeIn
}

func parsePetFields(o object) (petFieldsIn, error) {
	r := reader{o: o}
	in := petFieldsIn{Name: r.text("name"), BirthDate: r.date("birthDate")}
	if t := r.object("type"); t != nil && r.err == nil {
		pt, err := parsePetType(t)
		r.keep(err)
		in.Type = &pt
	}
	return in, r.err
}

func (in petFieldsIn) validate(v *validate.Validator) {
	v.NotNull("name", in.Name == nil)
	v.Size("name", in.Name, 0, 30)
	v.NotNull("birthDate", in.BirthDate == nil)
	v.PetAge("birthDate", in.BirthDate, validate.Today())
	v.NotNull("type", in.Type == nil)
	if in.Type != nil {
		in.Type.validate(v, "type.", true)
	}
}

func (in petFieldsIn) model() model.Pet {
	p := model.Pet{Name: str(in.Name), BirthDate: in.BirthDate}
	if in.Type != nil && in.Type.ID != nil {
		p.Type = model.PetType{ID: *in.Type.ID, Name: str(in.Type.Name)}
	}
	return p
}

// petIn is PetDto: the pet fields plus read-only id, ownerId and visits, which are validated but ignored.
type petIn struct {
	petFieldsIn
	ID, OwnerID *int
	Visits      []*visitIn
}

func parsePet(o object) (petIn, error) {
	fields, err := parsePetFields(o)
	if err != nil {
		return petIn{}, err
	}
	r := reader{o: o}
	in := petIn{petFieldsIn: fields, ID: r.integer("id"), OwnerID: r.integer("ownerId")}
	for _, item := range r.objects("visits") {
		if item == nil {
			in.Visits = append(in.Visits, nil)
			continue
		}
		vi, err := parseVisit(item)
		r.keep(err)
		in.Visits = append(in.Visits, &vi)
	}
	return in, r.err
}

func (in petIn) validate(v *validate.Validator) {
	in.petFieldsIn.validate(v)
	v.Min("id", in.ID, 0)
	v.Min("ownerId", in.OwnerID, 0)
	for i, vi := range in.Visits {
		if vi != nil {
			vi.validate(v, fmt.Sprintf("visits[%d].", i))
		}
	}
}

type visitFieldsIn struct {
	Date        *time.Time
	Description *string
}

func parseVisitFields(o object) (visitFieldsIn, error) {
	r := reader{o: o}
	in := visitFieldsIn{r.date("date"), r.text("description")}
	return in, r.err
}

func (in visitFieldsIn) validate(v *validate.Validator, prefix string) {
	v.NotNull(prefix+"description", in.Description == nil)
	v.Size(prefix+"description", in.Description, 1, 255)
}

func (in visitFieldsIn) model() model.Visit {
	return model.Visit{Date: in.Date, Description: str(in.Description)}
}

// visitIn is VisitDto.
type visitIn struct {
	visitFieldsIn
	ID, PetID *int
}

func parseVisit(o object) (visitIn, error) {
	fields, err := parseVisitFields(o)
	if err != nil {
		return visitIn{}, err
	}
	r := reader{o: o}
	in := visitIn{visitFieldsIn: fields, ID: r.integer("id"), PetID: r.integer("petId")}
	return in, r.err
}

func (in visitIn) validate(v *validate.Validator, prefix string) {
	in.visitFieldsIn.validate(v, prefix)
	v.Min(prefix+"id", in.ID, 0)
	v.NotNull(prefix+"petId", in.PetID == nil)
	v.Min(prefix+"petId", in.PetID, 0)
}

func (in visitIn) model() model.Visit {
	m := in.visitFieldsIn.model()
	m.PetID = *in.PetID
	return m
}

// specialtyIn is SpecialtyDto.
type specialtyIn struct {
	ID   *int
	Name *string
}

func parseSpecialty(o object) (specialtyIn, error) {
	r := reader{o: o}
	in := specialtyIn{r.integer("id"), r.text("name")}
	return in, r.err
}

func (in specialtyIn) validate(v *validate.Validator, prefix string) {
	v.Min(prefix+"id", in.ID, 0)
	v.NotNull(prefix+"name", in.Name == nil)
	v.Size(prefix+"name", in.Name, 1, 80)
}

// vetIn is VetDto.
type vetIn struct {
	ID                  *int
	FirstName, LastName *string
	Specialties         []*specialtyIn
	specialtiesPresent  bool
}

func parseVet(o object) (vetIn, error) {
	r := reader{o: o}
	in := vetIn{ID: r.integer("id"), FirstName: r.text("firstName"), LastName: r.text("lastName")}
	items := r.objects("specialties")
	in.specialtiesPresent = items != nil
	for _, item := range items {
		if item == nil {
			in.Specialties = append(in.Specialties, nil)
			continue
		}
		s, err := parseSpecialty(item)
		r.keep(err)
		in.Specialties = append(in.Specialties, &s)
	}
	return in, r.err
}

func (in vetIn) validate(v *validate.Validator) {
	v.Min("id", in.ID, 0)
	personNames(v, "", in.FirstName, in.LastName)
	v.NotNull("specialties", !in.specialtiesPresent)
	for i, s := range in.Specialties {
		if s != nil {
			s.validate(v, fmt.Sprintf("specialties[%d].", i))
		}
	}
}

// hasNullItem: Java dereferences each list element and fails with a NullPointerException.
func (in vetIn) hasNullItem() bool {
	for _, s := range in.Specialties {
		if s == nil {
			return true
		}
	}
	return false
}

func (in vetIn) model() model.Vet {
	m := model.Vet{FirstName: str(in.FirstName), LastName: str(in.LastName)}
	for _, s := range in.Specialties {
		m.Specialties = append(m.Specialties, model.Specialty{ID: intOr0(s.ID), Name: str(s.Name)})
	}
	return m
}

// userIn is UserDto.
type userIn struct {
	Username, Password *string
	Enabled            *bool
	Roles              []*string
	nullRole           bool
}

func parseUser(o object) (userIn, error) {
	r := reader{o: o}
	in := userIn{Username: r.text("username"), Password: r.text("password"), Enabled: r.boolean("enabled")}
	for _, item := range r.objects("roles") {
		if item == nil {
			in.nullRole = true
			in.Roles = append(in.Roles, nil)
			continue
		}
		ri := reader{o: item}
		in.Roles = append(in.Roles, ri.text("name"))
		r.keep(ri.err)
	}
	return in, r.err
}

func (in userIn) validate(v *validate.Validator) {
	v.NotNull("username", in.Username == nil)
	v.Size("username", in.Username, 1, 80)
	v.Size("password", in.Password, 1, 80)
	for i, name := range in.Roles {
		if in.nullRole && name == nil {
			continue
		}
		f := fmt.Sprintf("roles[%d].name", i)
		v.NotNull(f, name == nil)
		v.Size(f, name, 1, 80)
	}
}

func (in userIn) model() model.User {
	u := model.User{Username: str(in.Username), Password: in.Password, Enabled: in.Enabled}
	for _, name := range in.Roles {
		u.Roles = append(u.Roles, model.Role{Name: str(name)})
	}
	return u
}

func str(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func intOr0(n *int) int {
	if n == nil {
		return 0
	}
	return *n
}

// ---- response DTOs; field order follows the Java JSON output ----

type jsonDate time.Time

func (d jsonDate) MarshalJSON() ([]byte, error) {
	return []byte(`"` + time.Time(d).Format(time.DateOnly) + `"`), nil
}

func dateOut(t *time.Time) *jsonDate {
	if t == nil {
		return nil
	}
	d := jsonDate(*t)
	return &d
}

type ownerOut struct {
	FirstName string   `json:"firstName"`
	LastName  string   `json:"lastName"`
	Address   string   `json:"address"`
	City      string   `json:"city"`
	Telephone string   `json:"telephone"`
	Pets      []petOut `json:"pets"`
	ID        int      `json:"id"`
}

type petOut struct {
	Name      string     `json:"name"`
	BirthDate *jsonDate  `json:"birthDate"`
	Type      petTypeOut `json:"type"`
	ID        int        `json:"id"`
	Visits    []visitOut `json:"visits"`
	OwnerID   *int       `json:"ownerId"`
}

type petTypeOut struct {
	Name string `json:"name"`
	ID   int    `json:"id"`
}

type visitOut struct {
	Description string    `json:"description"`
	ID          int       `json:"id"`
	PetID       *int      `json:"petId"`
	Date        *jsonDate `json:"date"`
}

type vetOut struct {
	FirstName   string         `json:"firstName"`
	LastName    string         `json:"lastName"`
	Specialties []specialtyOut `json:"specialties"`
	ID          int            `json:"id"`
}

type specialtyOut struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type userOut struct {
	Username string    `json:"username"`
	Enabled  *bool     `json:"enabled"`
	Password *string   `json:"password"`
	Roles    []roleOut `json:"roles"`
}

type roleOut struct {
	Name string `json:"name"`
}

// The to*Out functions are the MapStruct mappers. Mapping a pet sorts its visits, which can fail
// exactly where Java's Pet.getVisits() throws.

func toOwnerOut(o model.Owner) (ownerOut, error) {
	pets := append([]model.Pet(nil), o.Pets...)
	model.SortPets(pets)
	out := ownerOut{FirstName: o.FirstName, LastName: o.LastName, Address: o.Address, City: o.City, Telephone: o.Telephone, Pets: []petOut{}, ID: o.ID}
	for _, p := range pets {
		po, err := toPetOut(p)
		if err != nil {
			return out, err
		}
		out.Pets = append(out.Pets, po)
	}
	return out, nil
}

func toPetOut(p model.Pet) (petOut, error) {
	visits := append([]model.Visit(nil), p.Visits...)
	if err := model.SortVisits(visits); err != nil {
		return petOut{}, err
	}
	out := petOut{Name: p.Name, BirthDate: dateOut(p.BirthDate), Type: toPetTypeOut(p.Type), ID: p.ID, Visits: []visitOut{}, OwnerID: p.OwnerID}
	for _, v := range visits {
		out.Visits = append(out.Visits, toVisitOut(v))
	}
	return out, nil
}

func toPetTypeOut(t model.PetType) petTypeOut { return petTypeOut{Name: t.Name, ID: t.ID} }

func toVisitOut(v model.Visit) visitOut {
	out := visitOut{Description: v.Description, ID: v.ID, Date: dateOut(v.Date)}
	if v.PetID != 0 {
		id := v.PetID
		out.PetID = &id
	}
	return out
}

func toVetOut(v model.Vet) vetOut {
	specs := append([]model.Specialty(nil), v.Specialties...)
	model.SortSpecialties(specs)
	out := vetOut{FirstName: v.FirstName, LastName: v.LastName, Specialties: []specialtyOut{}, ID: v.ID}
	for _, s := range specs {
		out.Specialties = append(out.Specialties, toSpecialtyOut(s))
	}
	return out
}

func toSpecialtyOut(s model.Specialty) specialtyOut { return specialtyOut{ID: s.ID, Name: s.Name} }

func toUserOut(u model.User) userOut {
	out := userOut{Username: u.Username, Enabled: u.Enabled, Password: u.Password, Roles: []roleOut{}}
	for _, r := range u.Roles {
		out.Roles = append(out.Roles, roleOut{Name: r.Name})
	}
	return out
}

func mapAll[T, O any](items []T, fn func(T) (O, error)) ([]O, error) {
	out := make([]O, 0, len(items))
	for _, it := range items {
		o, err := fn(it)
		if err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, nil
}

func noErr[T, O any](fn func(T) O) func(T) (O, error) {
	return func(t T) (O, error) { return fn(t), nil }
}

func (in petTypeIn) model() model.PetType {
	return model.PetType{ID: intOr0(in.ID), Name: str(in.Name)}
}

func (in specialtyIn) model() model.Specialty {
	return model.Specialty{ID: intOr0(in.ID), Name: str(in.Name)}
}
