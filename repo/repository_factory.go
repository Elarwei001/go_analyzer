package repo

// RepositoryFactory creates and manages repository instances
type RepositoryFactory struct {
	neo4jRepo *Neo4jRepository
}

// NewRepositoryFactory creates a new repository factory
func NewRepositoryFactory(uri, user, pass string) *RepositoryFactory {
	return &RepositoryFactory{
		neo4jRepo: NewNeo4jRepository(uri, user, pass),
	}
}

// GetGraphRepository returns a graph repository instance
func (f *RepositoryFactory) GetGraphRepository() GraphRepository {
	return f.neo4jRepo
}

// GetFunctionRepository returns a function-specific repository
func (f *RepositoryFactory) GetFunctionRepository() FunctionRepository {
	return NewFunctionRepository(f.neo4jRepo)
}

// GetRelationshipRepository returns a relationship-specific repository
func (f *RepositoryFactory) GetRelationshipRepository() RelationshipRepository {
	return NewRelationshipRepository(f.neo4jRepo)
}

// Connect establishes database connection
func (f *RepositoryFactory) Connect() error {
	return f.neo4jRepo.Connect()
}

// Close closes database connection
func (f *RepositoryFactory) Close() error {
	return f.neo4jRepo.Close()
}