# AGENTS.md - AI Proxy & Knowledge Tracker

## Visión del Proyecto
Crear un "Cerebro Digital" local e independiente. El sistema funciona como un proxy inverso (Man-in-the-Middle) que intercepta todas las peticiones a modelos de lenguaje (LLMs) realizadas desde entornos de desarrollo (IDE) o terminales (CLI). El objetivo principal es centralizar, almacenar y vectorizar el historial de interacciones para construir una base de conocimiento privada y consultable mediante búsqueda semántica (RAG), sin depender de los historiales cerrados de proveedores externos.

## Tecnologías
* **Lenguaje Base:** Go. Ideal por su manejo de concurrencia (goroutines para indexación en segundo plano) y rendimiento en servidores HTTP.
* **Base de Datos:** PostgreSQL con la extensión `pgvector`. Se encarga del almacenamiento relacional (sesiones, mensajes) y vectorial (embeddings para búsqueda por similitud).
* **Infraestructura:** Docker y Docker Compose para levantar la base de datos de manera aislada y reproducible.
* **Modelos e Inferencia:**
    * Ollama: Para ejecución de modelos locales (ej. Llama 3) y generación de embeddings (ej. `mxbai-embed-large`).
    * APIs Externas: Soporte opcional de ruteo para OpenAI, Anthropic o Groq cuando se requieran modelos de la nube.
* **Integración Cliente:** Extensiones de editores (como Continue.dev) o herramientas CLI configuradas para apuntar al endpoint local (`http://localhost:8080/v1`).

## Enfoque Arquitectónico (Approach)
El desarrollo se estructura en fases incrementales para asegurar un flujo funcional desde el inicio:

1.  **Fase 1: El Interceptor (Proxy Core)**
    * Levantar un servidor HTTP en Go que exponga el endpoint estándar: `POST /v1/chat/completions`.
    * Recibir el payload JSON, parsearlo y reenviarlo al proveedor correspondiente (Ollama local o API remota).
    * Devolver la respuesta al cliente manteniendo el formato original de stream o texto plano.

2.  **Fase 2: Persistencia (Memoria Cruda)**
    * Conectar Go con PostgreSQL.
    * Estructurar el schema relacional (tablas `sessions` y `messages`).
    * Almacenar cada par de Pregunta/Respuesta interceptado por el proxy antes de cerrar la conexión HTTP.

3.  **Fase 3: Vectorización (Preparando el RAG)**
    * Implementar un proceso en segundo plano (goroutines) que tome los mensajes nuevos, los envíe al modelo de embeddings de Ollama y guarde el vector resultante en la base de datos usando `pgvector`.

4.  **Fase 4: Recuperación y Contexto Inteligente**
    * Al recibir una nueva petición del usuario, generar su embedding en tiempo real.
    * Consultar a Postgres por las interacciones pasadas más similares semánticamente.
    * Inyectar ese contexto histórico en el prompt original antes de mandarlo al LLM, dotando a la herramienta de memoria sobre el código y las soluciones previas.
