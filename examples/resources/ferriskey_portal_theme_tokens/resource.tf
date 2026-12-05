resource "ferriskey_portal_theme_tokens" "this" {
  realm = "acme"
  config = jsonencode({
    colors = {
      primaryButton = "#0f766e"
      links         = "#0f766e"
    }
    darkColors = {
      pageBackground   = "#0a0a0a"
      widgetBackground = "#171717"
      bodyText         = "#f5f5f5"
    }
    borders = {
      buttonRadius = 6
    }
  })
}
