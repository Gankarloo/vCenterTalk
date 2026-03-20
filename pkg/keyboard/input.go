package keyboard

import "io"

// ReadInteractiveInput reads all input from r until EOF and returns it as a string.
func ReadInteractiveInput(r io.Reader) (string, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
