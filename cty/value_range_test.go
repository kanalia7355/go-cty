package cty

import (
	"fmt"
	"testing"
)

func TestValueRangeAsValue(t *testing.T) {
	tests := []struct {
		Input ValueRange
		Want  Value
	}{
		{
			ValueRange{
				ty: String,
				raw: &refinementNullable{
					isNull: tristateTrue,
				},
			},
			NullVal(String),
		},
		{
			ValueRange{
				ty: EmptyObject,
				raw: &refinementNullable{
					isNull: tristateFalse,
				},
			},
			UnknownVal(EmptyObject).RefineNotNull(),
		},
		{
			ValueRange{
				ty: String,
				raw: &refinementString{
					prefix: "foo:",
					refinementNullable: refinementNullable{
						isNull: tristateFalse,
					},
				},
			},
			UnknownVal(String).Refine().
				NotNull().
				StringPrefixFull("foo:").
				NewValue(),
		},
		{
			ValueRange{
				ty: List(String),
				raw: &refinementCollection{
					minLen: 2,
					maxLen: 2,
					refinementNullable: refinementNullable{
						isNull: tristateFalse,
					},
				},
			},
			ListVal([]Value{UnknownVal(String), UnknownVal(String)}),
		},
		{
			ValueRange{
				ty: Set(String),
				raw: &refinementCollection{
					minLen: 1,
					maxLen: 1,
					refinementNullable: refinementNullable{
						isNull: tristateFalse,
					},
				},
			},
			SetVal([]Value{UnknownVal(String)}),
		},
		{
			ValueRange{
				ty: String,
				raw: &refinementString{
					prefix: "boop:",
				},
			},
			UnknownVal(String).Refine().
				StringPrefixFull("boop:").
				NewValue(),
		},
		{
			DynamicVal.Range(),
			DynamicVal,
		},
		{
			NullVal(Number).Range(),
			NullVal(Number),
		},
		{
			StringVal("hello").Range(),
			UnknownVal(String).Refine().
				NotNull().
				StringPrefixFull("hello").
				NewValue(),
		},
		{
			True.Range(),
			UnknownVal(Bool).RefineNotNull(),
		},
		{
			NumberIntVal(32).Range(),
			NumberIntVal(32),
		},
		{
			ListValEmpty(String).Range(),
			ListValEmpty(String),
		},
		{
			SetValEmpty(String).Range(),
			SetValEmpty(String),
		},
		{
			MapValEmpty(String).Range(),
			MapValEmpty(String),
		},
		{
			ListVal([]Value{True}).Range(),
			ListVal([]Value{UnknownVal(Bool)}),
		},
		{
			ListVal([]Value{True, False}).Range(),
			ListVal([]Value{UnknownVal(Bool), UnknownVal(Bool)}),
		},
		{
			SetVal([]Value{True}).Range(),
			SetVal([]Value{UnknownVal(Bool)}),
		},
		{
			SetVal([]Value{True, False}).Range(),
			UnknownVal(Set(Bool)).Refine().
				NotNull().
				CollectionLength(2).
				NewValue(),
		},
		{
			SetVal([]Value{True}).Range(),
			SetVal([]Value{UnknownVal(Bool)}),
		},
		{
			MapVal(map[string]Value{"a": True}).Range(),
			UnknownVal(Map(Bool)).Refine().
				NotNull().
				CollectionLength(1).
				NewValue(),
		},
		{
			MapVal(map[string]Value{"a": True, "b": False}).Range(),
			UnknownVal(Map(Bool)).Refine().
				NotNull().
				CollectionLength(2).
				NewValue(),
		},
	}

	for _, test := range tests {
		t.Run(fmt.Sprintf("%#v", test.Input), func(t *testing.T) {
			got := test.Input.AsValue()
			if !got.RawEquals(test.Want) {
				t.Errorf("wrong result\ninput: %#v\ngot:   %#v\nwant:  %#v", test.Input, got, test.Want)

				// Some of the input values here rely on manually-constructed
				// unknown values with refinements, and so it's possible to
				// accidentally construct a shape that RefinementBuilder could
				// never actually produce and so would fail RawEquals above
				// despite being semantically equivalent. Therefore we also show
				// the internals here to help identify those problems, which
				// are typically bugs in this test rather than bugs in the
				// code being tested (but not necessarily!).
				t.Logf("innards of values:\ngot v:   %#v\ngot ty:  %#v\nwant v:  %#v\nwant ty: %#v", got.v, got.ty, test.Want.v, test.Want.ty)
			}
		})
	}
}

func TestCommonRangeNumberUnboundedEnd(t *testing.T) {
	// A number refinement can leave either end of its range unbounded, which
	// it represents with a nil bound value. commonRange must widen to the
	// unbounded end rather than compare against the nil value, which has no
	// type and so would panic.
	noLowerBound := UnknownVal(Number).Refine().
		NumberRangeUpperBound(NumberIntVal(10), true).
		NewValue()
	noUpperBound := UnknownVal(Number).Refine().
		NumberRangeLowerBound(NumberIntVal(3), true).
		NewValue()
	bounded := UnknownVal(Number).Refine().
		NumberRangeLowerBound(NumberIntVal(0), true).
		NumberRangeUpperBound(NumberIntVal(5), true).
		NewValue()

	tests := []struct {
		A, B      Value
		WantLower Value
		WantUpper Value
	}{
		{bounded, bounded, NumberIntVal(0), NumberIntVal(5)},
		{noLowerBound, bounded, NegativeInfinity, NumberIntVal(10)},
		{bounded, noLowerBound, NegativeInfinity, NumberIntVal(10)},
		{noUpperBound, bounded, NumberIntVal(0), PositiveInfinity},
		{bounded, noUpperBound, NumberIntVal(0), PositiveInfinity},
		{noLowerBound, noUpperBound, NegativeInfinity, PositiveInfinity},
	}

	for _, test := range tests {
		t.Run(fmt.Sprintf("%#v,%#v", test.A, test.B), func(t *testing.T) {
			got := commonRange(test.A.Range(), test.B.Range())
			gotLower, _ := got.NumberLowerBound()
			gotUpper, _ := got.NumberUpperBound()
			if !gotLower.RawEquals(test.WantLower) {
				t.Errorf("wrong lower bound\ngot:  %#v\nwant: %#v", gotLower, test.WantLower)
			}
			if !gotUpper.RawEquals(test.WantUpper) {
				t.Errorf("wrong upper bound\ngot:  %#v\nwant: %#v", gotUpper, test.WantUpper)
			}
		})
	}
}

func TestValueCondNumberUnboundedEnd(t *testing.T) {
	// Value.Cond reaches commonRange through UnknownChoice when the condition
	// is unknown, which is how an unbounded end of a number range used to
	// crash a caller that only evaluated an expression.
	noLowerBound := UnknownVal(Number).Refine().
		NumberRangeUpperBound(NumberIntVal(10), true).
		NewValue()
	bounded := UnknownVal(Number).Refine().
		NumberRangeLowerBound(NumberIntVal(0), true).
		NumberRangeUpperBound(NumberIntVal(5), true).
		NewValue()

	got := UnknownVal(Bool).Cond(noLowerBound, bounded)

	if !got.Type().Equals(Number) {
		t.Fatalf("wrong type\ngot:  %#v\nwant: %#v", got.Type(), Number)
	}
	if got.IsKnown() {
		t.Fatalf("result is known\ngot: %#v", got)
	}
	gotUpper, gotUpperInc := got.Range().NumberUpperBound()
	if !gotUpper.RawEquals(NumberIntVal(10)) || !gotUpperInc {
		t.Errorf("wrong upper bound\ngot:  %#v, inclusive=%t\nwant: %#v, inclusive=true", gotUpper, gotUpperInc, NumberIntVal(10))
	}
	gotLower, _ := got.Range().NumberLowerBound()
	if !gotLower.RawEquals(NegativeInfinity) {
		t.Errorf("wrong lower bound\ngot:  %#v\nwant: %#v", gotLower, NegativeInfinity)
	}
}
