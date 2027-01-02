if length != 1 or (.[0] | type != "object" or length == 0) then
  error("expected a nonempty ESC secrets object")
elif any(.[0][]; type != "string" or length == 0) then
  error("expected nonempty secret strings")
elif any(.[0] | keys[]; endswith(".go")) then
  error("refusing to pull Go source files into the checkout")
elif any(.[0] | keys[]; test("^[a-zA-Z0-9._-]+\\z") | not) or
     any(.[0] | keys[]; . == "." or startswith("..") or . == ".git" or . == ".gitignore" or . == ".ignore") then
  error("invalid local secret filename")
else
  .[0] | keys[]
end
