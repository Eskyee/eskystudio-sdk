# frozen_string_literal: true

require "json"
require "net/http"
require "uri"

module Eskystudio
  # Raised for non-2xx responses (RFC 9457 problem details).
  class Error < StandardError
    attr_reader :status, :problem

    def initialize(status, problem)
      @status = status
      @problem = problem
      detail = problem.is_a?(Hash) ? (problem["detail"] || problem["title"]) : problem.to_s
      detail ||= "HTTP #{status}"
      super("#{detail} (status #{status})")
    end

    def hint
      @problem.is_a?(Hash) ? @problem["hint"] : nil
    end
  end

  # Minimal synchronous client for the public read-only API.
  class Client
    DEFAULT_BASE_URL = "https://eskystudio.space/api/v1"

    attr_reader :base_url

    def initialize(base_url: DEFAULT_BASE_URL, timeout: 30)
      @base_url = base_url.sub(%r{/+\z}, "")
      @timeout = timeout
    end

    def overview(fields: nil)
      params = {}
      params["fields"] = Array(fields).join(",") if fields && !Array(fields).empty?
      get("/studio/overview", params)
    end

    def page(path)
      get("/pages", "path" => path)
    end

    def search_blog(query, limit: 5)
      get("/blog/search", "query" => query, "limit" => limit)
    end

    def case_studies(cursor: nil, limit: 20)
      params = { "limit" => limit }
      params["cursor"] = cursor if cursor
      get("/work/case-studies", params)
    end

    def company
      get("/company")
    end

    def health(detail: "summary")
      get("/health", "detail" => detail)
    end

    private

    def get(path, params = {})
      uri = URI.join("#{@base_url}/", path.sub(%r{\A/}, ""))
      clean = params.reject { |_k, v| v.nil? || v == "" }
      uri.query = URI.encode_www_form(clean) unless clean.empty?

      http = Net::HTTP.new(uri.host, uri.port)
      http.use_ssl = uri.scheme == "https"
      http.open_timeout = @timeout
      http.read_timeout = @timeout

      request = Net::HTTP::Get.new(uri)
      request["accept"] = "application/json"

      response = http.request(request)
      body = response.body.to_s
      parsed = begin
        JSON.parse(body)
      rescue JSON::ParserError
        body
      end

      code = response.code.to_i
      raise Error.new(code, parsed) unless code.between?(200, 299)

      parsed
    end
  end
end
