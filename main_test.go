package main

import "testing"

func TestObtenerNombre(t *testing.T) {
	usuario := Usuario{
		nombre: "Aileen",
	}

	resultado := usuario.ObtenerNombre()

	if resultado != "Aileen" {
		t.Errorf("Se esperaba Aileen, pero se obtuvo %s", resultado)
	}
}
func TestObtenerPlan(t *testing.T) {
	usuario := Usuario{
		plan: "Premium",
	}

	resultado := usuario.ObtenerPlan()

	if resultado != "Premium" {
		t.Errorf("Se esperaba Premium, pero se obtuvo %s", resultado)
	}
}
func TestValidarUsuario(t *testing.T) {
	err := validarUsuario("Carlos", "carlos@gmail.com", "123456")

	if err != nil {
		t.Errorf("Se esperaba un usuario válido, pero ocurrió un error: %v", err)
	}
}
func TestValidarUsuarioInvalido(t *testing.T) {
	err := validarUsuario("", "", "")

	if err == nil {
		t.Error("Se esperaba un error para los datos inválidos")
	}
}
func TestValidarUsuarioConDatosCompletos(t *testing.T) {
	err := validarUsuario("María", "maria@gmail.com", "clave123")

	if err != nil {
		t.Errorf("No debería existir un error: %v", err)
	}
}
func TestValidarUsuarioSinNombre(t *testing.T) {
	err := validarUsuario("", "carlos@gmail.com", "123456")

	if err == nil {
		t.Error("Se esperaba un error porque el nombre está vacío")
	}
}
func TestValidarUsuarioSinCorreo(t *testing.T) {
	err := validarUsuario("Carlos", "", "123456")

	if err == nil {
		t.Error("Se esperaba un error porque el correo está vacío")
	}
}
func TestValidarUsuarioSinClave(t *testing.T) {
	err := validarUsuario("Carlos", "carlos@gmail.com", "")

	if err == nil {
		t.Error("Se esperaba un error porque la contraseña está vacía")
	}
}
