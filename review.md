# NOTE

## Review
-  Never edit the generated files(especially the resolvers)
-  Always run `go generate` to update the generated files
-  Always run `go mod tidy` to update the go.mod file
- Always separate the your resolvers from the generated resolvers
 - The model package is used to define the input and output types of the GraphQL schema.(Like DTO)

## Resolvers
-  Resolvers are the functions that are responsible for resolving the fields of a GraphQL query or mutation.
