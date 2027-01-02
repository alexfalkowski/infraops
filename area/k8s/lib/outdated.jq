INDEX(.name) as $charts
| $releases[]
| ($charts[.chart].version // error("No stable version found for \(.chart)")) as $latest
| if .version == $latest then
    "\(.chart) \(.version) (current)"
  else
    "\(.chart) \(.version) -> \($latest)"
  end
