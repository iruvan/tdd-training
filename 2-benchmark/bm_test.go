package benchmark

import "testing"

func Test_calc1V2(t *testing.T) {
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
			got, err := Calc1V2(tt.args.a, tt.args.b)
			if (err != nil) != tt.wantErr {
				t.Errorf("error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("got = %v, want %v", got, tt.want)
			}

			got, err = Calc1V3(tt.args.a, tt.args.b)
			if (err != nil) != tt.wantErr {
				t.Errorf("error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("got = %v, want %v", got, tt.want)
			}

			got, err = Calc1V4(tt.args.a, tt.args.b)
			if (err != nil) != tt.wantErr {
				t.Errorf("error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("got = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_calc1_invalidDivisorMessage(t *testing.T) {
	const want = "b value must be greater than zero"
	funcs := map[string]func(a, b int) (string, error){
		"Calc1V2": Calc1V2,
		"Calc1V3": Calc1V3,
		"Calc1V4": Calc1V4,
	}
	for name, fn := range funcs {
		for _, b := range []int{0, -1} {
			if _, err := fn(10, b); err == nil || err.Error() != want {
				t.Errorf("%s(10, %d) error = %v, want %q", name, b, err, want)
			}
		}
	}
}
