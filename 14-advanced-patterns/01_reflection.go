// Phase 14, Exercise 1: Reflection
//
// The reflect package lets you inspect and manipulate types at runtime.
// Use cases: serialization, validation, ORMs, testing frameworks.
// Rule: "Clear is better than clever" -- use reflection sparingly.
//
// Run:  go run 01_reflection.go

package main

import (
	"fmt"
	"reflect"
	"strings"
)

type User struct {
	Name     string  `json:"name" validate:"required,min=2"`
	Email    string  `json:"email" validate:"required,email"`
	Age      int     `json:"age" validate:"min=0,max=150"`
	IsAdmin  bool    `json:"is_admin"`
	Balance  float64 `json:"balance"`
	internal string  // unexported
}

func main() {
	// ── Basic reflection: TypeOf and ValueOf ──
	fmt.Println("=== Basic Reflection ===")
	inspectValue(42)
	inspectValue("hello")
	inspectValue(3.14)
	inspectValue(true)
	inspectValue([]int{1, 2, 3})

	// ── Struct reflection ──
	fmt.Println("\n=== Struct Reflection ===")
	user := User{
		Name:    "Alice",
		Email:   "alice@example.com",
		Age:     30,
		IsAdmin: true,
		Balance: 1500.50,
	}
	inspectStruct(user)

	// ── Reading struct tags ──
	fmt.Println("\n=== Struct Tags ===")
	readTags(User{})

	// ── Modifying values with reflection ──
	fmt.Println("\n=== Modify via Reflection ===")
	x := 42
	fmt.Println("Before:", x)
	v := reflect.ValueOf(&x).Elem()
	v.SetInt(100)
	fmt.Println("After:", x)

	// Modify struct fields
	fmt.Printf("\nBefore: %+v\n", user)
	modifyStruct(&user)
	fmt.Printf("After:  %+v\n", user)

	// ── Custom struct validator ──
	fmt.Println("\n=== Custom Validator ===")
	validUser := User{Name: "Bob", Email: "bob@test.com", Age: 25}
	errors := validate(validUser)
	if len(errors) == 0 {
		fmt.Println("Valid user: OK")
	}

	invalidUser := User{Name: "", Email: "", Age: -5}
	errors = validate(invalidUser)
	for _, e := range errors {
		fmt.Println(" ", e)
	}

	// ── Dynamic function call ──
	fmt.Println("\n=== Dynamic Function Call ===")
	fn := reflect.ValueOf(add)
	args := []reflect.Value{reflect.ValueOf(10), reflect.ValueOf(20)}
	result := fn.Call(args)
	fmt.Println("add(10, 20) =", result[0].Int())

	// ── Creating values dynamically ──
	fmt.Println("\n=== Create Values Dynamically ===")
	sliceType := reflect.SliceOf(reflect.TypeOf(0))
	sliceVal := reflect.MakeSlice(sliceType, 0, 5)
	sliceVal = reflect.Append(sliceVal, reflect.ValueOf(10))
	sliceVal = reflect.Append(sliceVal, reflect.ValueOf(20))
	sliceVal = reflect.Append(sliceVal, reflect.ValueOf(30))
	fmt.Println("Dynamic slice:", sliceVal.Interface())

	mapType := reflect.MapOf(reflect.TypeOf(""), reflect.TypeOf(0))
	mapVal := reflect.MakeMap(mapType)
	mapVal.SetMapIndex(reflect.ValueOf("one"), reflect.ValueOf(1))
	mapVal.SetMapIndex(reflect.ValueOf("two"), reflect.ValueOf(2))
	fmt.Println("Dynamic map:", mapVal.Interface())
}

func inspectValue(v interface{}) {
	t := reflect.TypeOf(v)
	val := reflect.ValueOf(v)
	fmt.Printf("  Type: %-12s Kind: %-10s Value: %v\n", t, t.Kind(), val)
}

func inspectStruct(s interface{}) {
	t := reflect.TypeOf(s)
	v := reflect.ValueOf(s)

	fmt.Printf("Struct: %s (%d fields)\n", t.Name(), t.NumField())
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		value := v.Field(i)
		exported := "exported"
		if !field.IsExported() {
			exported = "UNEXPORTED"
			fmt.Printf("  %-10s %-10s %-12s %s\n", field.Name, field.Type, "(hidden)", exported)
			continue
		}
		fmt.Printf("  %-10s %-10s %-12v %s\n", field.Name, field.Type, value.Interface(), exported)
	}
}

func readTags(s interface{}) {
	t := reflect.TypeOf(s)
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		jsonTag := field.Tag.Get("json")
		validateTag := field.Tag.Get("validate")
		if jsonTag != "" || validateTag != "" {
			fmt.Printf("  %-10s json:%q validate:%q\n", field.Name, jsonTag, validateTag)
		}
	}
}

func modifyStruct(s interface{}) {
	v := reflect.ValueOf(s).Elem()
	nameField := v.FieldByName("Name")
	if nameField.IsValid() && nameField.CanSet() {
		nameField.SetString("Modified Alice")
	}
	ageField := v.FieldByName("Age")
	if ageField.IsValid() && ageField.CanSet() {
		ageField.SetInt(99)
	}
}

func validate(s interface{}) []string {
	var errors []string
	t := reflect.TypeOf(s)
	v := reflect.ValueOf(s)

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		value := v.Field(i)
		tag := field.Tag.Get("validate")
		if tag == "" {
			continue
		}

		rules := strings.Split(tag, ",")
		for _, rule := range rules {
			if rule == "required" {
				if value.IsZero() {
					errors = append(errors, fmt.Sprintf("%s: required field is empty", field.Name))
				}
			}
			if strings.HasPrefix(rule, "min=") {
				var minVal int
				fmt.Sscanf(rule, "min=%d", &minVal)
				switch value.Kind() {
				case reflect.Int:
					if int(value.Int()) < minVal {
						errors = append(errors, fmt.Sprintf("%s: value %d is less than min %d", field.Name, value.Int(), minVal))
					}
				case reflect.String:
					if len(value.String()) < minVal {
						errors = append(errors, fmt.Sprintf("%s: length %d is less than min %d", field.Name, len(value.String()), minVal))
					}
				}
			}
		}
	}
	return errors
}

func add(a, b int) int { return a + b }
