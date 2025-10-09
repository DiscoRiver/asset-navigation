# Start only the test container and dependencies
docker compose -p asset-navigation -f docker/compose.yml --profile test up -d
# Run tests
docker compose -p asset-navigation -f docker/compose.yml exec -T asset-navigation-test task test
# Optional: shut down after tests
docker compose -p asset-navigation -f docker/compose.yml --profile test down
