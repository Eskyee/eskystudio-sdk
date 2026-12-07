# frozen_string_literal: true

require_relative "eskystudio/version"
require_relative "eskystudio/client"

# Official Ruby client for the Esky Studio public API (eskystudio.space).
#
#   client = Eskystudio::Client.new
#   client.health                       # health check
#   client.overview(fields: ["studio"]) # studio overview
#   client.company                      # structured company info
#
# Docs: https://eskystudio.space/developers
# Spec: https://eskystudio.space/openapi.json
module Eskystudio
end
