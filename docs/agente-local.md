# Agente propio local (experimental)

`zabadev agent` es un primer agente conversacional de programación integrado en el CLI existente. Usa la API de Ollama directamente: **no incorpora Strands ni un modelo propio**. La documentación de [Strands sobre selección de modelos](https://strandsagents.com/docs/user-guide/harness/configure/model/) inspira el formato `proveedor/modelo`; las opciones y funcionalidades de Strands no son automáticamente compatibles.

## Instalar y arrancar

1. Instala Git, Go 1.24 o superior y [Ollama](https://ollama.com/download) en tu ordenador. Comprueba que Ollama está en marcha.
2. Descarga un modelo compatible con llamadas a herramientas, por ejemplo:

   ```bash
   ollama pull qwen2.5-coder:7b
   ```

3. En la carpeta de este repositorio, instala el CLI:

   ```bash
   go install ./cmd/zabadev
   ```

   Asegúrate de que `GOBIN` (o `GOPATH/bin`) esté en tu PATH. En Windows el ejecutable es `zabadev.exe`.
4. Entra en la carpeta del proyecto con el que quieres trabajar y ejecuta:

   ```bash
   zabadev agent
   # o elegir otro modelo descargado compatible con herramientas:
   zabadev agent --model ollama/nombre-del-modelo
   ```

Escribe tu petición y confirma cada lectura, escritura o comando con `s`; cualquier otra respuesta lo rechaza. `/exit` termina la sesión. El modelo predeterminado requiere varios GB de almacenamiento y RAM; la velocidad y calidad dependen del equipo. Hay modelos más pequeños, pero no todos siguen instrucciones o soportan herramientas correctamente.

## Coste y privacidad

Con Ollama ejecutándose **localmente** no necesitas clave ni pagas por petición y no hay una cuota impuesta por este agente. No es capacidad infinita: hay límites de memoria, contexto, hardware, tiempo y electricidad. La descarga del modelo necesita conexión; consulta su licencia antes de usarlo. El proveedor `ollama` usa por defecto `http://localhost:11434`; si cambias `OLLAMA_HOST` a un servidor remoto, los datos se enviarán a ese servidor. Los comandos shell que apruebes pueden acceder a Internet.

También existen adaptadores experimentales para `openai/`, `google/`, `groq/`, `openrouter/` y `custom/`, que envían la conversación y los resultados de herramientas al servicio configurado. Utilizan respectivamente `OPENAI_API_KEY`, `GOOGLE_API_KEY` (o `GEMINI_API_KEY`), `GROQ_API_KEY`, `OPENROUTER_API_KEY` y `CUSTOM_BASE_URL` (con `CUSTOM_API_KEY` opcional). Estos servicios pueden cobrar y aplicar límites, y no todos los modelos admiten herramientas o streaming. Verifica precios, disponibilidad y privacidad antes de usarlos. No publiques tus claves.

## Seguridad y limitaciones

- **No es un sandbox.** Cada llamada muestra su nombre y todos sus argumentos antes de pedir confirmación, incluidas las lecturas que podrían enviarse a un proveedor remoto. Revisa también rutas, contenido y comandos. El shell aprobado puede leer o modificar cualquier archivo accesible, ejecutar programas y conectarse a Internet; no se limita al directorio actual.
- No abras proyectos no fiables sin aislamiento de sistema operativo. Archivos y salidas pueden contener instrucciones maliciosas. No apruebes acceso a credenciales ni acciones que no comprendas; revisa el diff y prueba los cambios.
- Esta versión es experimental: herramientas de lectura y escritura de archivos y shell, respuestas en streaming e historial en memoria durante la sesión. No incluye memoria persistente, búsqueda integrada, edición por parches, interfaz gráfica, sandbox ni instalación automática de Ollama/modelos. El shell permite buscar texto con herramientas del sistema tras aprobación.
- La confirmación es por llamada; hay un límite de 20 rondas de herramientas por petición para evitar bucles. La lectura y salida de comandos están limitadas a 1 MiB; las operaciones shell tienen un plazo de dos minutos. La calidad depende del modelo.

## Interfaz gráfica: ZaBaDeV Studio

Desde la carpeta del proyecto con el que quieras trabajar, ejecuta:

```powershell
go install ./cmd/zabadev
zabadev gui
```

Se abrirá una interfaz en tu navegador. Si no se abre automáticamente, copia la dirección completa que aparece en la terminal. Déjala abierta mientras uses la aplicación y ciérrala con `Ctrl+C` al terminar. Para usar otro modelo ya descargado: `zabadev gui --model ollama/nombre-del-modelo`. El modo de terminal `zabadev agent` sigue disponible.

### Si Windows dice que la conexión fue rechazada

Ese mensaje significa que no hay un servidor Ollama escuchando en el puerto indicado; no significa que hayas escrito mal el saludo.

1. Abre **Ollama** desde el menú Inicio de Windows y espera a que arranque. Si no aparece, comprueba que esté instalado. Alternativamente ejecuta `ollama serve` en una terminal y mantenla abierta; si indica que el puerto ya está ocupado, no arranques una segunda instancia.
2. En **otra terminal**, ejecuta `ollama pull qwen2.5-coder:7b` y espera a que finalice la descarga. Se necesitan conexión, espacio en disco y suficiente memoria.
3. Ejecuta `ollama list` para comprobar que aparece el modelo. Vuelve a Studio y pulsa **Volver a comprobar**.
4. Si configuraste `OLLAMA_HOST`, comprueba que apunta al servidor correcto; por defecto se usa el servidor local. Studio no instala ni arranca Ollama por sí solo.

Studio es una interfaz web local experimental, no una aplicación nativa ni un servicio público. Escucha únicamente en `127.0.0.1`, usa una URL con token de sesión y solicita confirmación para cada herramienta. No compartas esa URL: quien la posea tiene acceso al agente mientras esté abierto. Los datos de la conversación se guardan solo en memoria hasta que cierres el proceso; recargar la página no los recupera visualmente. El botón **Nueva conversación** reinicia el historial del servidor. Las mismas advertencias sobre shell, archivos y proveedores remotos anteriores se aplican también aquí.
