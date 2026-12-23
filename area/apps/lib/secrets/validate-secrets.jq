def valid_abgleich_token:
  ."einblick-api" | test("^einblick_abgleich_[A-Za-z0-9_-]{43}\\z");

($keys | split("\n") | unique) as $mounted
| if type != "object" or keys != $mounted then
    error("ESC keys must match the mounted keys in lean/\($app).yaml")
  elif any(.[]; type != "string" or length == 0) then
    error("expected nonempty secret strings")
  elif $app == "abgleich" and (valid_abgleich_token | not) then
    error("invalid Abgleich bearer")
  else
    .
  end
