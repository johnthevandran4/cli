package cli

// Reset clears the flag's internal state.
func (f *StringFlag) Reset() {
	f.HasBeenSet = false
	f.Value = f.DefaultValue
}