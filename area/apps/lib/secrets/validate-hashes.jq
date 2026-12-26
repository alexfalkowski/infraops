# Only hash: references are opaque token digests. password_hash: uses bcrypt.
def hashes:
  . as $secrets
  | ($keys | split("\n"))[]
  | $secrets[.];

if all(hashes; test("^[0-9a-fA-F]{64}\\z")) then
  ."abgleich-hash" | ascii_downcase
else
  error("invalid Einblick token hash")
end
