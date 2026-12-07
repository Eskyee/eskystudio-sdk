# frozen_string_literal: true

require_relative "lib/eskystudio/version"

Gem::Specification.new do |spec|
  spec.name = "eskystudio"
  spec.version = Eskystudio::VERSION
  spec.authors = ["Esky Studio"]
  spec.email = ["contact@eskystudio.space"]

  spec.summary = "Official Ruby client for the Esky Studio public API (eskystudio.space)."
  spec.description = "Studio overview, pages, blog search, case studies, company info and health from the terminal — dependency-free."
  spec.homepage = "https://eskystudio.space/developers"
  spec.license = "MIT"
  spec.required_ruby_version = ">= 2.6"

  spec.metadata["homepage_uri"] = spec.homepage
  spec.metadata["source_code_uri"] = "https://github.com/Eskyee/eskystudio-sdk/tree/main/sdk/ruby"
  spec.metadata["documentation_uri"] = "https://eskystudio.space/openapi.json"
  spec.metadata["bug_tracker_uri"] = "https://github.com/Eskyee/eskystudio-sdk/issues"
  spec.metadata["changelog_uri"] = "https://eskystudio.space/changelog"

  spec.files = Dir["lib/**/*.rb"] + ["README.md"]
  spec.require_paths = ["lib"]
end
