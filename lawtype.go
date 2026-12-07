package lexlegis

import "reflect"

type optionalMethod struct {
	iface      reflect.Type
	name, form string
}

// optionalMethods lists the optional methods of a law.
func optionalMethods() []optionalMethod {
	return []optionalMethod{
		{name: "Rejections", form: "Rejections() []error", iface: reflect.TypeFor[rejecter]()},
		{name: "Runs", form: "Runs() int", iface: reflect.TypeFor[runLimit]()},
		{name: "MaxActions", form: "MaxActions() int", iface: reflect.TypeFor[stepLimit]()},
		{name: "BeforeRun", form: "BeforeRun() error", iface: reflect.TypeFor[beforeRun]()},
		{name: "AfterRun", form: "AfterRun() error", iface: reflect.TypeFor[afterRun]()},
	}
}

// inspectLaw returns the name of the law type L. It also checks the optional
// methods. It calls no project code.
func inspectLaw[L Law]() (string, error) {
	t := reflect.TypeFor[L]()
	name, err := lawName(t)
	if err != nil {
		return "", err
	}
	return name, checkOptionalMethods("law "+name, t)
}

// checkOptionalMethods rejects an optional method that the library would not
// call: a wrong signature, or a method of an embedded type that is not promoted.
// t is a pointer to a struct.
func checkOptionalMethods(subject string, t reflect.Type) error {
	for _, m := range optionalMethods() {
		if _, ok := t.MethodByName(m.name); ok {
			if !t.Implements(m.iface) {
				return configErrorf(subject, "method %s has a wrong signature, want %s", m.name, m.form)
			}
			continue
		}
		if !embedsMethod(t.Elem(), m.name, map[reflect.Type]bool{}) {
			continue
		}
		fix := "declare " + m.form + " on the law type"
		if hasOwnField(t.Elem(), m.name) {
			fix = "rename the field " + m.name + " of the law type"
		}
		return configErrorf(subject, "method %s of an embedded type is ambiguous or hidden, %s", m.name, fix)
	}
	return nil
}

// embedsMethod reports whether a type embedded in the struct t, at any depth,
// has the method. seen stops a type that embeds itself through a pointer.
func embedsMethod(t reflect.Type, method string, seen map[reflect.Type]bool) bool {
	for f := range t.Fields() {
		if !f.Anonymous {
			continue
		}
		e := f.Type
		if e.Kind() == reflect.Pointer {
			e = e.Elem()
		}
		if seen[e] {
			continue
		}
		seen[e] = true
		withMethods := e
		if e.Kind() != reflect.Interface {
			withMethods = reflect.PointerTo(e)
		}
		if _, ok := withMethods.MethodByName(method); ok {
			return true
		}
		if e.Kind() == reflect.Struct && embedsMethod(e, method, seen) {
			return true
		}
	}
	return false
}

func hasOwnField(t reflect.Type, name string) bool {
	for f := range t.Fields() {
		if f.Name == name {
			return true
		}
	}
	return false
}
