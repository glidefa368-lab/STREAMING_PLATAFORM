package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
)

var sesiones = make(map[string]string)
var sesionesMutex sync.RWMutex

type Respuesta struct {
	Mensaje string `json:"mensaje"`
	Datos   any    `json:"datos,omitempty"`
}

type contenidoJSON struct {
	Nombre    string `json:"nombre"`
	Tipo      string `json:"tipo"`
	Categoria string `json:"categoria"`
}

type usuarioRequest struct {
	Nombre string `json:"nombre"`
	Correo string `json:"correo"`
	Clave  string `json:"clave"`
	Plan   string `json:"plan"`
}

func enviarJSON(w http.ResponseWriter, datos any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(datos)
}

// Servicio 1: Página principal.
func inicioHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, `<!DOCTYPE html>
<html lang="es">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>NEONVERSE | Streaming</title>

<style>
* {
    margin: 0;
    padding: 0;
    box-sizing: border-box;
}

body {
    background: #080711;
    color: white;
    font-family: Arial, sans-serif;
}

header {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 25px 7%;
    background: #100c20;
    border-bottom: 1px solid #8b20ff;
}

.logo {
    color: #e500ff;
    font-size: 27px;
    font-weight: bold;
    letter-spacing: 3px;
    text-shadow: 0 0 15px #e500ff;
}

nav a {
    color: white;
    text-decoration: none;
    margin-left: 25px;
}

nav a:hover {
    color: #00eaff;
}

.hero {
    min-height: 480px;
    padding: 110px 8%;
    background:
    linear-gradient(90deg, #080711 15%, #080711cc 60%, transparent),
    linear-gradient(135deg, #251044, #090817 60%, #380c49);
}

.hero h1 {
    font-size: 55px;
    color: #00eaff;
    text-shadow: 0 0 20px #00eaff;
    margin-bottom: 20px;
}

.hero p {
    font-size: 18px;
    max-width: 550px;
    line-height: 1.7;
    color: #d4cce5;
}

.btn {
    display: inline-block;
    margin-top: 30px;
    padding: 15px 28px;
    background: #e500ff;
    color: white;
    text-decoration: none;
    font-weight: bold;
    border-radius: 5px;
    box-shadow: 0 0 18px #e500ff;
}

.btn:hover {
    background: #00dfff;
    box-shadow: 0 0 25px #00dfff;
}

.catalogo {
    padding: 55px 7%;
}

.catalogo h2 {
    color: #00eaff;
    font-size: 28px;
    margin-bottom: 30px;
}

.peliculas {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(190px, 1fr));
    gap: 22px;
}

.card {
    min-height: 220px;
    padding: 25px;
    background: linear-gradient(145deg, #211638, #100d1d);
    border: 1px solid #7826a8;
    border-radius: 10px;
    transition: 0.3s;
}

.card:hover {
    transform: translateY(-8px);
    border-color: #00eaff;
    box-shadow: 0 0 20px #00eaff55;
}

.card h3 {
    color: #f000ff;
    margin: 35px 0 12px;
}

.card p {
    color: #c4bad6;
}

footer {
    text-align: center;
    padding: 30px;
    color: #81758f;
    border-top: 1px solid #542078;
}

@media(max-width: 600px) {
    header {
        flex-direction: column;
        gap: 20px;
    }
    nav a {
        margin: 0 8px;
    }
    .hero h1 {
        font-size: 38px;
    }
}
</style>
</head>

<body>

<header>
    <div class="logo">NEONVERSE</div>
    <nav>
        <a href="/">Inicio</a>
        <a href="/login">Iniciar sesión</a>
        <a href="/registro">Registrarse</a>
    </nav>
</header>

<section class="hero">
    <h1>WELCOME TO THE FUTURE</h1>
    <p>
        El futuro del entretenimiento comienza aquí.
        Explora películas, series y universos digitales
        en una experiencia de streaming diferente.
    </p>
    <a href="/catalogo" class="btn">EXPLORAR AHORA</a>
</section>

<section class="catalogo">
    <h2>◈ UNIVERSOS DESTACADOS</h2>

    <div class="peliculas">
        <div class="card">
            <h3>NEON CITY</h3>
            <p>Un futuro donde la tecnología domina el mundo.</p>
        </div>

        <div class="card">
            <h3>DARK MATRIX</h3>
            <p>Realidades digitales y secretos ocultos.</p>
        </div>

        <div class="card">
            <h3>GALAXY 2099</h3>
            <p>Una aventura más allá de las estrellas.</p>
        </div>

        <div class="card">
            <h3>LAST SIGNAL</h3>
            <p>El último mensaje de una civilización.</p>
        </div>
    </div>
</section>

<footer>
    NEONVERSE © 2026 | THE FUTURE IS NOW
</footer>

</body>
</html>`)
}

// Servicio 2: Consultar catálogo.
func catalogoHandler(w http.ResponseWriter, r *http.Request) {
	var resultados []contenidoJSON

	datosMutex.RLock()

	for _, c := range catalogo {
		resultados = append(resultados, contenidoJSON{
			Nombre:    c.nombre,
			Tipo:      c.tipo,
			Categoria: c.categoria,
		})
	}

	datosMutex.RUnlock()

	enviarJSON(w, resultados)
}

// Servicio 3: Buscar contenido.
func buscarHandler(w http.ResponseWriter, r *http.Request) {
	termino := strings.ToLower(r.URL.Query().Get("q"))
	var resultados []contenidoJSON

	datosMutex.RLock()

	for _, c := range catalogo {
		if strings.Contains(strings.ToLower(c.nombre), termino) ||
			strings.Contains(strings.ToLower(c.categoria), termino) {
			resultados = append(resultados, contenidoJSON{
				Nombre:    c.nombre,
				Tipo:      c.tipo,
				Categoria: c.categoria,
			})
		}
	}

	datosMutex.RUnlock()

	enviarJSON(w, resultados)
}

// Servicio 4: Consultar cantidad de contenidos.
func cantidadHandler(w http.ResponseWriter, r *http.Request) {
	datosMutex.RLock()
	cantidad := len(catalogo)
	datosMutex.RUnlock()

	enviarJSON(w, Respuesta{
		Mensaje: "Cantidad de contenidos",
		Datos:   cantidad,
	})
}

// Servicio 5: Registrar usuario.
func registroWebHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		fmt.Fprint(w, `<!DOCTYPE html>
<html lang="es">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>NEONVERSE | Registro</title>
<style>
body {
	background: #080711;
	color: white;
	font-family: Arial, sans-serif;
	display: flex;
	justify-content: center;
	align-items: center;
	min-height: 100vh;
}
.formulario {
	background: #171027;
	padding: 40px;
	border: 1px solid #e500ff;
	border-radius: 12px;
	width: 320px;
	box-shadow: 0 0 25px #e500ff55;
}
h1 { color: #e500ff; text-align: center; }
p { text-align: center; color: #c4bad6; }
input, select, button {
	width: 100%;
	padding: 13px;
	margin-top: 15px;
	border-radius: 5px;
	box-sizing: border-box;
}
input, select {
	background: #080711;
	color: white;
	border: 1px solid #7826a8;
}
button {
	background: #e500ff;
	color: white;
	border: none;
	font-weight: bold;
	cursor: pointer;
}
#resultado { margin-top: 15px; }
a { color: #00eaff; }
</style>
</head>
<body>
<div class="formulario">
<h1>NEONVERSE</h1>
<p>Crea tu cuenta y entra a tu universo digital</p>
<form id="registro">
<input name="Nombre" placeholder="Nombre completo" required>
<input name="Correo" type="email" placeholder="Correo electrónico" required>
<input name="Clave" type="password" placeholder="Contraseña" required>
<select name="Plan">
<option value="Básico">Plan Básico</option>
<option value="Estándar">Plan Estándar</option>
<option value="Premium">Plan Premium</option>
</select>
<button type="submit">CREAR CUENTA</button>
</form>
<p id="resultado"></p>
<p><a href="/login">¿Ya tienes cuenta? Inicia sesión</a></p>
</div>
<script>
document.getElementById("registro").addEventListener("submit", async function(e) {
	e.preventDefault();
	const datos = Object.fromEntries(new FormData(this));
	const respuesta = await fetch("/registro", {
		method: "POST",
		headers: {"Content-Type": "application/json"},
		body: JSON.stringify(datos)
	});
	const resultado = await respuesta.text();
	document.getElementById("resultado").textContent = resultado;
	if (respuesta.ok) {
		document.getElementById("resultado").textContent = "¡Cuenta creada! Ya puedes iniciar sesión.";
	}
});
</script>
</body>
</html>`)
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", 405)
		return
	}

	var datos usuarioRequest
	if err := json.NewDecoder(r.Body).Decode(&datos); err != nil {
		http.Error(w, "Datos inválidos", 400)
		return
	}

	if err := validarUsuario(datos.Nombre, datos.Correo, datos.Clave); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}

	datosMutex.Lock()

	for _, u := range usuarios {
		if strings.EqualFold(u.correo, datos.Correo) {
			datosMutex.Unlock()
			http.Error(w, "Correo ya registrado", 409)
			return
		}
	}

	usuarios = append(usuarios, Usuario{
		nombre: datos.Nombre,
		correo: datos.Correo,
		clave:  datos.Clave,
		plan:   datos.Plan,
	})

	datosMutex.Unlock()

	if err := guardarDatos(); err != nil {
		http.Error(w, "Error al guardar el usuario", 500)
		return
	}

	enviarJSON(w, Respuesta{Mensaje: "Usuario registrado correctamente"})
}

// Servicio 6: Iniciar sesión.
func loginWebHandler(w http.ResponseWriter, r *http.Request) {

	// Mostrar formulario al entrar desde el navegador.
	if r.Method == http.MethodGet {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		fmt.Fprint(w, `<!DOCTYPE html>
<html lang="es">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>NEONVERSE | Login</title>
<style>
* { box-sizing: border-box; }
body {
    margin: 0;
    min-height: 100vh;
    display: flex;
    align-items: center;
    justify-content: center;
    background: radial-gradient(circle at top, #24104b, #050510 65%);
    font-family: Arial, sans-serif;
    color: white;
}
.login {
    width: 90%;
    max-width: 400px;
    padding: 40px;
    background: rgba(15, 15, 40, .95);
    border: 1px solid #a020f0;
    border-radius: 18px;
    box-shadow: 0 0 25px #8a2be2;
    text-align: center;
}
h1 { color: #d946ff; letter-spacing: 4px; }
p { color: #aaa; }
input {
    width: 100%;
    padding: 14px;
    margin: 12px 0;
    background: #080818;
    border: 1px solid #00eaff;
    border-radius: 8px;
    color: white;
}
button {
    width: 100%;
    padding: 14px;
    margin-top: 15px;
    background: linear-gradient(90deg, #8a2be2, #00d9ff);
    border: none;
    border-radius: 8px;
    color: white;
    font-weight: bold;
    cursor: pointer;
}
#mensaje { margin-top: 18px; }
</style>
</head>
<body>
<div class="login">
<h1>NEONVERSE</h1>
<p>Accede a tu universo digital</p>
<form id="loginForm">
<input type="email" id="correo" placeholder="Correo electrónico" required>
<input type="password" id="clave" placeholder="Contraseña" required>
<button type="submit">INICIAR SESIÓN</button>
</form>
<div id="mensaje"></div>
</div>
<script>
document.getElementById("loginForm").addEventListener("submit", async function(e) {
    e.preventDefault();
    const mensaje = document.getElementById("mensaje");

    try {
        const respuesta = await fetch("/login", {
            method: "POST",
            headers: {"Content-Type": "application/json"},
            body: JSON.stringify({
                Correo: document.getElementById("correo").value,
                Clave: document.getElementById("clave").value
            })
        });

        if (respuesta.ok) {
    window.location.href = "/inicio";
} else {
    const resultado = await respuesta.text();
    mensaje.textContent = resultado;
}
    } catch (error) {
        mensaje.textContent = "Error de conexión con el servidor.";
    }
});
</script>
</body>
</html>`)
		return
	}

	// Procesar inicio de sesión.
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", 405)
		return
	}

	var datos usuarioRequest
	if err := json.NewDecoder(r.Body).Decode(&datos); err != nil {
		http.Error(w, "Datos inválidos", 400)
		return
	}

	datosMutex.RLock()

	correoEncontrado := ""

	for _, u := range usuarios {
		if strings.EqualFold(u.correo, datos.Correo) && u.clave == datos.Clave {
			correoEncontrado = u.correo
			break
		}
	}

	datosMutex.RUnlock()

	if correoEncontrado == "" {
		http.Error(w, "Credenciales incorrectas", 401)
		return
	}

	sesionesMutex.Lock()
	idSesion := fmt.Sprintf("%s-%d", correoEncontrado, len(sesiones)+1)
	sesiones[idSesion] = correoEncontrado
	sesionesMutex.Unlock()

	http.SetCookie(w, &http.Cookie{
		Name:     "neonverse_session",
		Value:    idSesion,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	http.Redirect(w, r, "/inicio", http.StatusSeeOther)
}

// Servicio 7: Gestionar suscripciones.
func suscripcionWebHandler(w http.ResponseWriter, r *http.Request) {
	correo := r.URL.Query().Get("correo")

	if r.Method == http.MethodPost {
		var datos usuarioRequest

		if err := json.NewDecoder(r.Body).Decode(&datos); err != nil {
			http.Error(w, "Datos inválidos", 400)
			return
		}

		correo = datos.Correo

		if datos.Plan != "Básico" && datos.Plan != "Estándar" && datos.Plan != "Premium" {
			http.Error(w, "Plan no válido", 400)
			return
		}

		datosMutex.Lock()

		encontrado := false
		for i := range usuarios {
			if strings.EqualFold(usuarios[i].correo, correo) {
				usuarios[i].plan = datos.Plan
				encontrado = true
				break
			}
		}

		datosMutex.Unlock()

		if !encontrado {
			http.Error(w, "Usuario no encontrado", 404)
			return
		}

		if err := guardarDatos(); err != nil {
			http.Error(w, "Error al guardar la suscripción", 500)
			return
		}

		enviarJSON(w, Respuesta{Mensaje: "Suscripción actualizada"})
		return
	} else if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", 405)
		return
	}

	datosMutex.RLock()

	planEncontrado := ""
	for _, u := range usuarios {
		if strings.EqualFold(u.correo, correo) {
			planEncontrado = u.plan
			break
		}
	}

	datosMutex.RUnlock()

	if planEncontrado != "" {
		enviarJSON(w, Respuesta{Mensaje: "Plan actual", Datos: planEncontrado})
		return
	}

	http.Error(w, "Usuario no encontrado", 404)
}

// Servicio 8: Reproducir contenido.
func reproducirWebHandler(w http.ResponseWriter, r *http.Request) {
	nombre := r.URL.Query().Get("nombre")
	cookie, err := r.Cookie("neonverse_session")
	if err != nil {
		http.Error(w, "Debes iniciar sesión", http.StatusUnauthorized)
		return
	}

	sesionesMutex.RLock()
	correo, existe := sesiones[cookie.Value]
	sesionesMutex.RUnlock()

	if !existe {
		http.Error(w, "Sesión no válida", http.StatusUnauthorized)
		return
	}

	datosMutex.RLock()
	contenidoEncontrado := ""

	for _, c := range catalogo {
		if strings.EqualFold(c.nombre, nombre) {
			contenidoEncontrado = c.nombre
			break
		}
	}
	datosMutex.RUnlock()

	if contenidoEncontrado == "" {
		http.Error(w, "Contenido no encontrado", http.StatusNotFound)
		return
	}

	datosMutex.Lock()
	usuarioEncontrado := false

	for i := range usuarios {
		if strings.EqualFold(usuarios[i].correo, correo) {
			usuarios[i].historial = append(usuarios[i].historial, contenidoEncontrado)
			usuarioEncontrado = true
			break
		}
	}

	datosMutex.Unlock()

	if !usuarioEncontrado {
		http.Error(w, "Usuario no encontrado", http.StatusNotFound)
		return
	}

	if err := guardarDatos(); err != nil {
		http.Error(w, "Error al guardar el historial", 500)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	fmt.Fprint(w, `
		<!DOCTYPE html>
		<html lang="es">
		<head>
			<meta charset="UTF-8">
			<meta name="viewport" content="width=device-width, initial-scale=1.0">
			<title>NEONVERSE - Reproduciendo</title>
			<style>
				body {
					margin: 0;
					background: #080014;
					color: white;
					font-family: Arial, sans-serif;
					text-align: center;
					padding: 40px 20px;
				}
				h1 { color: #00f7ff; }
				.player {
					max-width: 800px;
					height: 350px;
					margin: 30px auto;
					background: linear-gradient(135deg, #16002e, #310044);
					border: 2px solid #e500ff;
					border-radius: 15px;
					display: flex;
					align-items: center;
					justify-content: center;
					box-shadow: 0 0 25px #e500ff;
				}
				.play {
					font-size: 65px;
					color: #00f7ff;
				}
				a {
					display: inline-block;
					margin-top: 20px;
					padding: 14px 25px;
					background: #e500ff;
					color: white;
					text-decoration: none;
					border-radius: 8px;
					font-weight: bold;
				}
			</style>
		</head>
		<body>
			<h1>NEONVERSE</h1>
			<h2>AHORA REPRODUCIENDO</h2>
			<h2>`)

	fmt.Fprint(w, contenidoEncontrado)

	fmt.Fprint(w, `</h2>
			<div class="player">
				<div>
					<div class="play">▶</div>
					<p>VISTA DE DEMOSTRACIÓN</p>
				</div>
			</div>
			<a href="/inicio">VOLVER AL CATÁLOGO</a>
		</body>
		</html>
	`)
}
func panelHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, `<!DOCTYPE html>
<html lang="es">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>NEONVERSE | Mi universo</title>
<style>
* { box-sizing: border-box; }
body {
	margin: 0;
	background: #080711;
	color: white;
	font-family: Arial, sans-serif;
}
header {
	padding: 25px 7%;
	background: #100c20;
	border-bottom: 1px solid #e500ff;
	display: flex;
	justify-content: space-between;
	align-items: center;
}
.logo {
	color: #e500ff;
	font-size: 27px;
	font-weight: bold;
	letter-spacing: 3px;
}
nav a {
	color: white;
	text-decoration: none;
	margin-left: 20px;
}
nav a:hover { color: #00eaff; }
.hero {
	padding: 80px 8%;
	background: linear-gradient(120deg, #251044, #080711 75%);
}
.hero h1 {
	color: #00eaff;
	font-size: 42px;
	text-shadow: 0 0 15px #00eaff;
}
.hero p { color: #d4cce5; font-size: 18px; }
.catalogo { padding: 40px 7%; }
.catalogo h2 { color: #00eaff; }
.peliculas {
	display: grid;
	grid-template-columns: repeat(auto-fit, minmax(190px, 1fr));
	gap: 22px;
}
.card {
	background: linear-gradient(145deg, #211638, #100d1d);
	border: 1px solid #7826a8;
	border-radius: 10px;
	padding: 25px;
	min-height: 180px;
	transition: .3s;
}
.card:hover {
	transform: translateY(-7px);
	border-color: #00eaff;
	box-shadow: 0 0 20px #00eaff55;
}
.card h3 { color: #f000ff; margin-top: 30px; }
.card p { color: #c4bad6; }
footer {
	text-align: center;
	padding: 25px;
	color: #81758f;
	border-top: 1px solid #542078;
}
@media(max-width:600px) {
	header { flex-direction: column; gap: 20px; }
	nav a { margin: 0 8px; }
	.hero h1 { font-size: 32px; }
}
</style>
</head>
<body>
<header>
<div class="logo">NEONVERSE</div>
<nav>
<a href="/inicio">Inicio</a>
<a href="/catalogo">Catálogo</a>
<a href="/mis-favoritos">♡ Mis favoritos</a>
<a href="/login">Cerrar sesión</a>
</nav>
</header>
<section class="hero">
<h1>BIENVENIDO A TU UNIVERSO</h1>
<p>Descubre nuevas historias, películas y series en un solo lugar.</p>
</section>
<section class="catalogo">
<h2>◈ PELÍCULAS Y SERIES DESTACADAS</h2>
<input type="text" id="buscador" placeholder="Buscar películas o series..." oninput="buscarContenido()" style="width:100%; padding:15px; margin-bottom:25px; background:#100c20; color:white; border:1px solid #e500ff; border-radius:8px;">
<div class="peliculas" id="peliculas">
<p>Cargando catálogo...</p>
</div>
</section>
<footer>NEONVERSE © 2026 | THE FUTURE IS NOW</footer>
<script>
function crearBotonFavorito(item) {
    const favorito = document.createElement("button");
    favorito.textContent = "♡ AGREGAR A FAVORITOS";
    favorito.style.cssText = "margin-top:10px;padding:12px;background:#00eaff;color:#080711;border:0;border-radius:5px;cursor:pointer;font-weight:bold;";

    favorito.onclick = function() {
        fetch("/favoritos", {
            method: "POST",
            headers: {
                "Content-Type": "application/json"
            },
            body: JSON.stringify({ nombre: item.nombre })
        })
        .then(respuesta => respuesta.json())
        .then(datos => {
            favorito.textContent = datos.mensaje;
        })
        .catch(() => alert("No se pudo guardar el favorito. Inicia sesión nuevamente."));
    };

    return favorito;
}
fetch("/catalogo")
.then(respuesta => respuesta.json())
.then(datos => {
	const contenedor = document.getElementById("peliculas");
	contenedor.innerHTML = "";
	datos.forEach(item => {
		const tarjeta = document.createElement("div");
		tarjeta.className = "card";
		const titulo = document.createElement("h3");
		titulo.textContent = item.nombre;
		const tipo = document.createElement("p");
		tipo.textContent = item.tipo + " | " + item.categoria;
		tarjeta.appendChild(titulo);
		tarjeta.appendChild(tipo);

		const boton = document.createElement("button");
		boton.textContent = "▶ REPRODUCIR";
		boton.style.cssText = "margin-top:15px;padding:12px;background:#e500ff;color:white;border:0;border-radius:5px;cursor:pointer;font-weight:bold;";

		boton.onclick = function() {
    	window.location.href = "/reproducir?nombre=" + encodeURIComponent(item.nombre);
};

		tarjeta.appendChild(boton);
		tarjeta.appendChild(crearBotonFavorito(item));
		contenedor.appendChild(tarjeta);
	});
})
		.catch(() => {
		document.getElementById("peliculas").textContent = "No se pudo cargar el catálogo.";
});
		function buscarContenido() {
    	const termino = document.getElementById("buscador").value;

    	fetch("/buscar?q=" + encodeURIComponent(termino))
    	.then(respuesta => respuesta.json())
    	.then(datos => {
        	
	const contenedor = document.getElementById("peliculas");
        contenedor.innerHTML = "";

        datos.forEach(item => {
            const tarjeta = document.createElement("div");
            tarjeta.className = "card";

            const titulo = document.createElement("h3");
            titulo.textContent = item.nombre;

            const tipo = document.createElement("p");
            tipo.textContent = item.tipo + " | " + item.categoria;

            tarjeta.appendChild(titulo);
tarjeta.appendChild(tipo);

const boton = document.createElement("button");
boton.textContent = "▶ REPRODUCIR";
boton.style.cssText = "margin-top:15px;padding:12px;background:#e500ff;color:white;border:0;border-radius:5px;cursor:pointer;font-weight:bold;";

boton.onclick = function() {
    window.location.href = "/reproducir?nombre=" + encodeURIComponent(item.nombre);
};

tarjeta.appendChild(boton);
tarjeta.appendChild(crearBotonFavorito(item));
contenedor.appendChild(tarjeta);
        });
    });
}
</script>
</body>
</html>`)
}
func favoritosWebHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Método no permitido", 405)
		return
	}

	cookie, err := r.Cookie("neonverse_session")
	if err != nil {
		http.Error(w, "Debes iniciar sesión", 401)
		return
	}

	sesionesMutex.RLock()
	correo, existe := sesiones[cookie.Value]
	sesionesMutex.RUnlock()

	if !existe {
		http.Error(w, "Sesión no válida", 401)
		return
	}

	var datos struct {
		Nombre string `json:"nombre"`
	}

	if err := json.NewDecoder(r.Body).Decode(&datos); err != nil {
		http.Error(w, "Datos inválidos", 400)
		return
	}

	if datos.Nombre == "" {
		http.Error(w, "Nombre no válido", 400)
		return
	}

	datosMutex.Lock()

	usuarioEncontrado := false
	mensaje := ""

	for i := range usuarios {
		if strings.EqualFold(usuarios[i].correo, correo) {
			usuarioEncontrado = true
			favoritoEncontrado := false

			for j, favorito := range usuarios[i].favoritos {
				if strings.EqualFold(favorito, datos.Nombre) {
					usuarios[i].favoritos = append(
						usuarios[i].favoritos[:j],
						usuarios[i].favoritos[j+1:]...,
					)
					favoritoEncontrado = true
					mensaje = "Favorito eliminado"
					break
				}
			}

			if !favoritoEncontrado {
				usuarios[i].favoritos = append(usuarios[i].favoritos, datos.Nombre)
				mensaje = "Favorito agregado"
			}

			break
		}
	}

	datosMutex.Unlock()

	if !usuarioEncontrado {
		http.Error(w, "Usuario no encontrado", 404)
		return
	}

	if err := guardarDatos(); err != nil {
		http.Error(w, "Error al guardar", 500)
		return
	}

	enviarJSON(w, Respuesta{Mensaje: mensaje})
}
func misFavoritosHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("neonverse_session")
	if err != nil {
		http.Error(w, "Debes iniciar sesión", 401)
		return
	}

	sesionesMutex.RLock()
	correo, existe := sesiones[cookie.Value]
	sesionesMutex.RUnlock()

	if !existe {
		http.Error(w, "Sesión no válida", 401)
		return
	}

	var favoritos []string

	datosMutex.RLock()

	for _, u := range usuarios {
		if strings.EqualFold(u.correo, correo) {
			favoritos = append([]string(nil), u.favoritos...)
			break
		}
	}

	datosMutex.RUnlock()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	fmt.Fprint(w, `<!DOCTYPE html>
<html lang="es">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>NEONVERSE | Mis favoritos</title>
<style>
body {
    margin: 0;
    padding: 35px;
    background: #080711;
    color: white;
    font-family: Arial, sans-serif;
}
h1 { color: #00eaff; }
.card {
    background: #211638;
    border: 1px solid #e500ff;
    border-radius: 10px;
    padding: 20px;
    margin: 15px 0;
}
button {
    padding: 10px;
    background: #e500ff;
    color: white;
    border: 0;
    border-radius: 5px;
    cursor: pointer;
}
a { color: #00eaff; }
</style>
</head>
<body>
<h1>♡ MIS FAVORITOS</h1>
<a href="/inicio">Volver al catálogo</a>
<div>`)

	if len(favoritos) == 0 {
		fmt.Fprint(w, "<p>Aún no tienes favoritos guardados.</p>")
	}

	for _, nombre := range favoritos {
		nombreSeguro := strings.NewReplacer(
			"&", "&amp;",
			"<", "&lt;",
			">", "&gt;",
			`"`, "&quot;",
			"'", "&#39;",
		).Replace(nombre)

		fmt.Fprintf(w, `
<div class="card">
<h3>%s</h3>
<button onclick="eliminarFavorito('%s')">♡ Quitar de favoritos</button>
</div>`, nombreSeguro, nombreSeguro)
	}

	fmt.Fprint(w, `
<script>
function eliminarFavorito(nombre) {
    fetch("/favoritos", {
        method: "POST",
        headers: {"Content-Type": "application/json"},
        body: JSON.stringify({nombre: nombre})
    })
    .then(() => location.reload())
    .catch(() => alert("No se pudo eliminar el favorito"));
}
</script>
</body>
</html>`)
}
func historialHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Método no permitido", 405)
		return
	}

	cookie, err := r.Cookie("neonverse_session")
	if err != nil {
		http.Error(w, "Debes iniciar sesión", 401)
		return
	}

	sesionesMutex.RLock()
	correo, existe := sesiones[cookie.Value]
	sesionesMutex.RUnlock()

	if !existe {
		http.Error(w, "Sesión no válida", 401)
		return
	}

	var historial []string

	datosMutex.RLock()

	usuarioEncontrado := false
	for _, u := range usuarios {
		if strings.EqualFold(u.correo, correo) {
			historial = append([]string(nil), u.historial...)
			usuarioEncontrado = true
			break
		}
	}

	datosMutex.RUnlock()

	if !usuarioEncontrado {
		http.Error(w, "Usuario no encontrado", 404)
		return
	}

	enviarJSON(w, Respuesta{
		Mensaje: "Historial de reproducciones",
		Datos:   historial,
	})
}

// Iniciar servidor web.
func iniciarServidorWeb() {
	mux := http.NewServeMux()

	mux.HandleFunc("/", inicioHandler)
	mux.HandleFunc("/catalogo", catalogoHandler)
	mux.HandleFunc("/buscar", buscarHandler)
	mux.HandleFunc("/cantidad", cantidadHandler)
	mux.HandleFunc("/registro", registroWebHandler)
	mux.HandleFunc("/login", loginWebHandler)
	mux.HandleFunc("/inicio", panelHandler)
	mux.HandleFunc("/suscripcion", suscripcionWebHandler)
	mux.HandleFunc("/reproducir", reproducirWebHandler)
	mux.HandleFunc("/favoritos", favoritosWebHandler)
	mux.HandleFunc("/mis-favoritos", misFavoritosHandler)
	mux.HandleFunc("/historial", historialHandler)
	fmt.Println("Servidor web iniciado en http://localhost:8080")

	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		fmt.Println("Error al iniciar servidor:", err)
	}
}
