if $action == "images" then
  .images
elif $action == "load" or $action == "verify" then
  .apps - .inactive
else
  .apps
end
| .[]
