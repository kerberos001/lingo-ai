local redis = require "resty.redis"
local cjson = require "cjson"

local AudioEventHandler = {
  PRIORITY = 1000,
  VERSION = "1.0.0",
}

function AudioEventHandler:access(conf)
  -- 1. Ignorar preflight OPTIONS de CORS
  if kong.request.get_method() == "OPTIONS" then
    return
  end

  -- 2. Conectar a Redis
  local red = redis:new()
  red:set_timeout(2000)

  local ok, err = red:connect(conf.redis_host, conf.redis_port)
  if not ok then
    kong.log.err("Error conectando a Redis: ", err)
    return kong.response.exit(500, { message = "Error interno de conexión a Redis" })
  end

  -- 3. LEER EL CUERPO DE LA PETICIÓN USANDO NGINX DIRECTO
  ngx.req.read_body()
  local raw_body = ngx.req.get_body_data()

  -- Si el archivo supera el búfer de memoria de NGINX, se escribe temporalmente en disco
  if not raw_body then
    local body_file = ngx.req.get_body_file()
    if body_file then
      local file = io.open(body_file, "rb")
      if file then
        raw_body = file:read("*all")
        file:close()
      end
    end
  end

  -- Validación: Verificar si se leyeron bytes
  if not raw_body or #raw_body == 0 then
    kong.log.err("El cuerpo de la petición se recibió vacío.")
    return kong.response.exit(400, { message = "El cuerpo de la petición no contiene archivo de audio" })
  end

  -- 4. Extraer Headers
  local headers = kong.request.get_headers()
  local job_id = headers["x-job-id"] or (ngx.time() .. "-" .. math.random(1000, 9999))

  -- 5. Codificar el cuerpo a Base64
  local audio_base64 = ngx.encode_base64(raw_body)

  -- 6. Estructurar el evento para Redis
  local event_payload = {
    job_id = job_id,
    event_type = "process_audio",
    audio_base64 = audio_base64,
    content_type = headers["content-type"] or "multipart/form-data",
    timestamp = ngx.time()
  }

  -- 7. Publicar evento en la lista de Redis
  local res, err_push = red:rpush(conf.redis_queue, cjson.encode(event_payload))
  if not res then
    kong.log.err("Error enviando evento a Redis: ", err_push)
    return kong.response.exit(500, { message = "Error al registrar evento de audio" })
  end

  red:set_keepalive(10000, 100)

  -- 8. Respuesta exitosa para Next.js
  return kong.response.exit(202, { 
    message = "Audio recibido e ingresado en cola de transcripción", 
    job_id = job_id 
  })
end

return AudioEventHandler