# Load Test Corpus

This directory holds all test data for the secondmem load test strategy.

## Structure

```
corpus/
├── README.md                     # This file
├── generate_corpus.go            # Synthetic Tier 3 generator (Step 1)
├── wikipedia-article-list.txt    # Curated 200-article list (Step 2)
├── download_datasets.sh          # Automated download for Tier 1 + 2 (Step 3)
│
├── tier1-wikipedia/              # 200 Wikipedia articles (CC-BY-SA)
├── tier2-domain-specific/        # Domain-specific corpora
└── tier3-synthetic/              # Generated edge cases
```

## Quick Start

```bash
# Step 1: Generate synthetic Tier 3 corpus (no downloads needed)
go run generate_corpus.go --output tier3-synthetic/

# Step 2: Download Tier 1 Wikipedia articles
bash download_datasets.sh --tier 1 --output tier1-wikipedia/

# Step 3: Download Tier 2 domain corpora
bash download_datasets.sh --tier 2 --output tier2-domain-specific/

# Verify corpus
find . -name "*.txt" | wc -l   # Should be ~565
```

## Dataset Sources and Licenses

| Dataset | Source | License | Size |
|---------|--------|---------|------|
| Wikipedia | https://en.wikipedia.org/w/api.php | CC-BY-SA 4.0 | 200 articles |
| Paul Graham Essays | http://www.paulgraham.com/articles.html | Public (research use) | 30 essays |
| arXiv Abstracts | https://export.arxiv.org/api/query | CC0 Public Domain | 100 abstracts |
| AOSA Book | https://aosabook.org/en/ | CC-BY 3.0 | 10 chapters |
| Farnam Street | https://fs.blog/ | Public posts | 30 articles |
| PubMed Abstracts | https://eutils.ncbi.nlm.nih.gov/ | Public Domain | 80 abstracts |
| James Clear | https://jamesclear.com/articles | Public posts | 20 articles |
| Tier 3 Synthetic | Generated locally | N/A | 95 files |

## Curated Wikipedia Articles by Domain

### /ai-ml/ (25 articles)
Articles selected for dense cross-references and comprehensive coverage:
- Transformer (machine learning)
- Attention mechanism
- GPT-4
- BERT (language model)
- Convolutional neural network
- Recurrent neural network
- Backpropagation
- Generative adversarial network
- Reinforcement learning
- Transfer learning
- Natural language processing
- Computer vision
- Large language model
- OpenAI
- DeepMind
- AlphaGo
- Word2vec
- Diffusion model
- Prompt engineering
- Fine-tuning (deep learning)
- Zero-shot learning
- Mixture of experts
- Tokenization (NLP)
- Embedding (machine learning)
- Neural scaling laws

### /startups/ (25 articles)
- Y Combinator
- Product-market fit
- Lean startup
- Venture capital
- Angel investor
- Startup accelerator
- Minimum viable product
- Pivoting (business)
- Growth hacking
- Paul Graham
- Sam Altman
- Peter Thiel
- Marc Andreessen
- Series A round
- Unicorn (finance)
- Runway (startup finance)
- Customer discovery
- Chasm (book)
- Dropbox
- Airbnb
- Stripe (company)
- Network effect
- Freemium
- Burn rate
- Silicon Valley

### /engineering/ (25 articles)
- MapReduce
- Kubernetes
- Git
- Microservices
- CAP theorem
- Distributed computing
- REST (representational state transfer)
- Docker (software)
- PostgreSQL
- Redis
- Apache Kafka
- gRPC
- The Twelve-Factor App
- Agile software development
- Test-driven development
- Continuous integration
- DevOps
- Infrastructure as code
- Service mesh
- Event-driven architecture
- GraphQL
- WebAssembly
- Rust (programming language)
- Go (programming language)
- Observability (software)

### /productivity/ (25 articles)
- Getting Things Done
- Pomodoro Technique
- Eisenhower matrix
- Deep work
- Flow (psychology)
- Time blocking
- Inbox zero
- Personal knowledge management
- Zettelkasten
- Spaced repetition
- Active recall
- Habit loop
- Atomic habits
- Morning routine
- Cal Newport
- David Allen (author)
- Focus (psychology)
- Procrastination
- Decision fatigue
- Single-tasking
- Digital minimalism
- Time management
- Note-taking
- Personal productivity
- Work-life balance

### /mental-models/ (25 articles)
- First-principles thinking
- Second-order thinking
- Occam's razor
- Bayes' theorem
- Inversion (thinking)
- Mental model
- Dunning-Kruger effect
- Survivorship bias
- Confirmation bias
- Sunk cost fallacy
- Availability heuristic
- Anchoring (cognitive bias)
- Regression to the mean
- System 1 and System 2
- Charlie Munger
- Nassim Nicholas Taleb
- Black swan theory
- Antifragility
- Feynman technique
- Pareto principle
- Hanlon's razor
- Map–territory relation
- Opportunity cost
- Thinking, Fast and Slow
- The Great Mental Models

### /people-insights/ (25 articles)
- Emotional intelligence
- Maslow's hierarchy of needs
- Myers-Briggs Type Indicator
- Leadership
- Organizational behavior
- Motivation
- Cognitive behavioral therapy
- Growth mindset
- Empathy
- Psychological safety
- Daniel Kahneman
- Carol Dweck
- Adam Grant
- Brené Brown
- Dale Carnegie
- Influence (book)
- Nonviolent communication
- Active listening
- Conflict resolution
- Persuasion
- Social proof
- Reciprocity (social psychology)
- Trust
- Vulnerability
- Resilience (psychology)

### /research/ (25 articles)
- Scientific method
- Peer review
- Meta-analysis
- Randomized controlled trial
- Publication bias
- Replication crisis
- Research design
- Statistical significance
- P-value
- Null hypothesis
- Literature review
- Systematic review
- Bayesian statistics
- Qualitative research
- Grounded theory
- Ethnography
- Case study (research)
- Survey methodology
- Longitudinal study
- Correlation does not imply causation
- Confounding variable
- Effect size
- Reproducibility
- Open science
- Preregistration (science)

### /business/ (25 articles)
- Porter's five forces
- SWOT analysis
- Business model canvas
- Blue ocean strategy
- Disruption (economics)
- Competitive advantage
- BCG matrix
- Value chain
- Customer lifetime value
- Net promoter score
- Unit economics
- Market segmentation
- Brand equity
- Supply chain management
- Economies of scale
- Platform economy
- Winner-take-all
- Vertical integration
- Flywheel effect
- Pricing strategies
- Sales funnel
- Customer acquisition cost
- Recurring revenue
- Operating leverage
- Total addressable market

### /cross-domain/ (25 articles — span 2+ domains)
- AI safety (ai-ml + research + people)
- Technology ethics (engineering + mental-models + business)
- Effective altruism (mental-models + people + research)
- Startup culture (startups + people-insights)
- Programmer productivity (engineering + productivity)
- Cognitive load theory (mental-models + engineering + productivity)
- Data-driven decision making (business + research + engineering)
- Founder psychology (startups + people-insights + mental-models)
- Algorithmic bias (ai-ml + mental-models + business)
- Remote work (productivity + engineering + people-insights)
- Open source software (engineering + business + people-insights)
- Knowledge management (productivity + research + engineering)
- Decision-making under uncertainty (mental-models + business + research)
- Innovation management (startups + business + engineering)
- Human-computer interaction (engineering + people-insights)
- Learning theory (productivity + research + mental-models)
- Organizational learning (business + people-insights + mental-models)
- Platform business model (business + engineering + startups)
- Augmented intelligence (ai-ml + people-insights + engineering)
- Behavioral economics (mental-models + research + business)
- Tech company culture (startups + engineering + people-insights)
- Democratization of AI (ai-ml + business + people-insights)
- Systems thinking (mental-models + engineering + business)
- Knowledge economy (business + research + productivity)
- Future of work (business + productivity + engineering)

## Notes for AI Agent

- All `.txt` files in this corpus will be passed to `secondmem ingest` as text files
- File names follow the pattern: `{domain}-{slug}-{index}.txt`
- Each file should be self-contained (no inter-file references by filename, only by content)
- Wikipedia article text must be plain text (no wikitext markup), extract with `explaintext=1` API param
- Paul Graham essays: strip HTML, keep paragraph structure
- arXiv: title + abstract + keywords per file (one paper per file)
