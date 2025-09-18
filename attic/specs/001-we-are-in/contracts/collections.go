// Package contracts defines generic collection types for TVision
// Using Go 1.23+ generics for type-safe collections
package contracts

// ViewCollection provides a type-safe collection of views
type ViewCollection[T TView] interface {
	Add(view T)
	Remove(view T) bool
	Get(index int) (T, bool)
	Find(predicate func(T) bool) (T, bool)
	ForEach(fn func(T))
	Count() int
	Clear()
	ToSlice() []T
}

// Stack provides a generic stack implementation
type Stack[T any] interface {
	Push(item T)
	Pop() (T, bool)
	Peek() (T, bool)
	IsEmpty() bool
	Size() int
	Clear()
}

// EventHandler provides type-safe event handling
type EventHandler[E any] interface {
	Handle(event E) bool
}

// Observable provides a generic observer pattern
type Observable[T any] interface {
	Subscribe(observer func(T))
	Unsubscribe(observer func(T)) bool
	Notify(value T)
}

// Result provides a generic result type (like Rust's Result)
type Result[T any] struct {
	value T
	err   error
}

func Ok[T any](value T) Result[T] {
	return Result[T]{value: value}
}

func Err[T any](err error) Result[T] {
	var zero T
	return Result[T]{value: zero, err: err}
}

func (r Result[T]) IsOk() bool {
	return r.err == nil
}

func (r Result[T]) IsErr() bool {
	return r.err != nil
}

func (r Result[T]) Unwrap() T {
	if r.err != nil {
		panic(r.err)
	}
	return r.value
}

func (r Result[T]) UnwrapOr(defaultValue T) T {
	if r.err != nil {
		return defaultValue
	}
	return r.value
}

// Option provides a generic optional type (like Rust's Option)
type Option[T any] struct {
	value *T
}

func Some[T any](value T) Option[T] {
	return Option[T]{value: &value}
}

func None[T any]() Option[T] {
	return Option[T]{value: nil}
}

func (o Option[T]) IsSome() bool {
	return o.value != nil
}

func (o Option[T]) IsNone() bool {
	return o.value == nil
}

func (o Option[T]) Unwrap() T {
	if o.value == nil {
		panic("called Unwrap on None value")
	}
	return *o.value
}

func (o Option[T]) UnwrapOr(defaultValue T) T {
	if o.value == nil {
		return defaultValue
	}
	return *o.value
}