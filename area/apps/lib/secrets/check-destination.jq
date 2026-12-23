if .secrets[$key] != null and $rotate != "true" then
  error("credential exists, specify rotate=true to replace it")
else
  true
end
