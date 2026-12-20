package basic

import (
	"reflect"
	"testing"
)

func Test_Calc1(t *testing.T) {
	type args struct {
		a int
		b int
	}
	tests := []struct {
		name    string
		args    args
		want    string
		wantErr bool
	}{
		{
			name:    "success",
			args:    args{a: 10, b: 2},
			want:    `{"divider":2,"result":"the result is : 5"}`,
			wantErr: false,
		},
		{
			name:    "unexpected b input",
			args:    args{a: 10, b: 0},
			want:    "",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Calc1(tt.args.a, tt.args.b)
			if (err != nil) != tt.wantErr {
				t.Errorf("calc1() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("calc1() got = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_Calc1_invalidDivisorMessage(t *testing.T) {
	const want = "b value must be greater than zero"
	for _, b := range []int{0, -1} {
		if _, err := Calc1(10, b); err == nil || err.Error() != want {
			t.Errorf("Calc1(10, %d) error = %v, want %q", b, err, want)
		}
	}
}
