{
  apiVersion: "v1",
  kind: "Secret",
  metadata: {
    name: $name,
    namespace: "lean"
  },
  type: "Opaque",
  data: map_values(@base64)
}
