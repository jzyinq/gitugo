# gitugo
CLI tool for speeding up searching repositories in your organization.

It fetches your organization repository list and store it in local cache file,
then utilize [fuzzy search finder](https://github.com/junegunn/fzf) to speed up finding specific repository and perform any action on it.

# TODOs
- [ ] Proper config file  
- [ ] cache per organization
- [ ] GraphQL queries for more flexible search (not limited to single repository)
  - remember to optimize first pull (graphql queries cannot be goroutined - each request requires cursor id for next page)