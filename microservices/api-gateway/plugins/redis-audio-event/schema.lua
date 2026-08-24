local typedefs = require "kong.db.schema.typedefs"

return {
  name = "redis-audio-event",
  fields = {
    { config = {
        type = "record",
        fields = {
          { redis_host = typedefs.host({ default = "127.0.0.1" }) },
          { redis_port = typedefs.port({ default = 6379 }) },
          { redis_queue = { type = "string", default = "audio_jobs" } },
        },
      },
    },
  },
}