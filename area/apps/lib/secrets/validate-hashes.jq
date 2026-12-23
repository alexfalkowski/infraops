def hashes:
  to_entries[]
  | select(.key | endswith("-hash"))
  | .value;

if all(hashes; test("^[0-9a-fA-F]{64}\\z")) then
  ."abgleich-hash" | ascii_downcase
else
  error("invalid Einblick token hash")
end
