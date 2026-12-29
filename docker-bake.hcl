variable "VERSION" { default = "dev" }
variable "REVISION" { default = "n/a" }

target "slim" {
  dockerfile = "_docker/Dockerfile.slim"
  args       = { VERSION = VERSION, REVISION = REVISION }
}

target "docker-metadata-action" {
  tags = ["filestorage:dev"]
}

target "default" {
  inherits   = ["docker-metadata-action"]
  dockerfile = "_docker/Dockerfile"
  contexts   = { "gtstef/filebrowser:slim" = "target:slim" }
}
