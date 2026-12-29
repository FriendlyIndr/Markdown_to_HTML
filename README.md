How to use it:

# Clone the repository
git clone https://github.com/USERNAME/markdown-to-html.git

cd markdown-to-html

# Download dependencies
go mod download

# Create your Markdown file
cp examples/sample.md post.md

# Generate HTML
go run . post.md index.html "My First Blog Post"

Create or paste a Markdown (.md) file in the root directory. Then run the following command:

go run main.go post.md index.html

# Where could it be used?

- Documentation sites
- Blogs
- Company knowledge bases