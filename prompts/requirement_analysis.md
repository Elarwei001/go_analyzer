# Requirement Analysis Prompt

## Purpose
This prompt analyzes natural language software requirements to understand what code changes might be needed, extracting structured information that can be used to map requirements to relevant code sections.

## Prompt Template

```
Analyze this software requirement to understand what code changes might be needed:

Requirement: "{requirement_text}"

Extract structured information in this exact JSON format:
{
  "intent": "What the user wants to achieve in technical terms",
  "entities": [
    {"text": "user", "type": "business_object", "confidence": 0.9},
    {"text": "login", "type": "action", "confidence": 0.8}
  ],
  "domain_context": "authentication|payments|inventory|user_management|reporting|integration|etc",
  "requirement_type": "feature|bugfix|enhancement|refactor|performance|security",
  "technical_implications": [
    "needs new database table",
    "requires API endpoint changes", 
    "affects user interface"
  ]
}

Entity types: business_object, action, constraint, attribute, system, integration
Focus on extracting actionable technical insights.
```

## Usage Notes

- **Entity Types**:
  - `business_object`: Core domain objects (user, order, product, etc.)
  - `action`: Operations or behaviors (create, update, validate, etc.)
  - `constraint`: Business rules or limitations
  - `attribute`: Properties or characteristics
  - `system`: External systems or components
  - `integration`: Third-party services or APIs

- **Domain Contexts**: Choose the most relevant domain area
- **Requirement Types**: Categorize the type of change requested
- **Technical Implications**: List specific technical changes that might be needed

## Example Usage

**Input**: "Add ability for users to reset their password via email"

**Expected Output**:
```json
{
  "intent": "Implement password reset functionality with email verification",
  "entities": [
    {"text": "user", "type": "business_object", "confidence": 0.95},
    {"text": "password", "type": "attribute", "confidence": 0.9},
    {"text": "reset", "type": "action", "confidence": 0.9},
    {"text": "email", "type": "system", "confidence": 0.85}
  ],
  "domain_context": "authentication",
  "requirement_type": "feature",
  "technical_implications": [
    "needs password reset token storage",
    "requires email service integration",
    "needs new API endpoints for reset flow",
    "requires frontend reset form"
  ]
}
```