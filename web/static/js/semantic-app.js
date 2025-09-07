class SemanticAnalyzer {
    constructor() {
        this.isProcessing = false;
        this.currentData = null;
        this.init();
    }

    init() {
        console.log('🧠 Initializing Semantic Analyzer...');
        this.bindEvents();
        this.bindTabs();
    }

    bindTabs() {
        const tabs = document.querySelectorAll('.tab');
        const tabContents = document.querySelectorAll('.tab-content');

        tabs.forEach(tab => {
            tab.addEventListener('click', (e) => {
                const targetTab = e.target.dataset.tab;
                
                // Remove active class from all tabs and content
                tabs.forEach(t => t.classList.remove('active'));
                tabContents.forEach(content => content.classList.remove('active'));
                
                // Add active class to clicked tab and corresponding content
                e.target.classList.add('active');
                document.getElementById(targetTab + '-tab').classList.add('active');
            });
        });
    }

    bindEvents() {
        console.log('🔗 Binding events...');
        
        // Repository Analysis
        const analyzeForm = document.getElementById('analyzeForm');
        if (analyzeForm) {
            console.log('✅ Found analyzeForm, binding submit event');
            analyzeForm.addEventListener('submit', (e) => {
                console.log('📝 Form submitted!');
                e.preventDefault();
                this.analyzeRepository();
            });
        } else {
            console.error('❌ analyzeForm not found!');
        }

        // Requirement Processing
        const requirementForm = document.getElementById('requirementForm');
        if (requirementForm) {
            requirementForm.addEventListener('submit', (e) => {
                e.preventDefault();
                this.processRequirement();
            });
        }

        // Semantic Search
        const searchBtn = document.getElementById('searchBtn');
        if (searchBtn) {
            searchBtn.addEventListener('click', () => {
                this.searchFunctions();
            });
        }

        // Solution Generation
        const solutionForm = document.getElementById('solutionForm');
        if (solutionForm) {
            solutionForm.addEventListener('submit', (e) => {
                e.preventDefault();
                this.generateSolution();
            });
        }
    }

    async analyzeRepository() {
        console.log('🚀 analyzeRepository called!');
        
        if (this.isProcessing) {
            console.log('⚠️ Already processing, skipping');
            return;
        }

        const repoUrl = document.getElementById('repoUrl').value.trim();
        console.log('📝 Repository URL:', repoUrl);
        
        if (!repoUrl) {
            console.log('❌ No repository URL provided');
            this.showStatus('analyzeStatus', 'Please enter a repository URL', 'error');
            return;
        }

        if (!this.validateGitHubUrl(repoUrl)) {
            console.log('❌ Invalid GitHub URL');
            this.showStatus('analyzeStatus', 'Please enter a valid GitHub URL', 'error');
            return;
        }

        console.log('✅ Starting analysis process...');
        this.isProcessing = true;
        this.setButtonState('analyzeBtn', true, '⏳ Analyzing...');
        this.showStatus('analyzeStatus', '🚀 Starting semantic analysis...', 'info');
        this.showProgress();
        console.log('📊 Progress should be visible now');

        try {
            const response = await fetch('/api/analyze', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({ repo_url: repoUrl })
            });

            const result = await response.json();

            if (result.success) {
                this.showStatus('analyzeStatus', '✅ Analysis started! This may take several minutes...', 'success');
                this.pollAnalysisProgress();
            } else {
                this.showStatus('analyzeStatus', `❌ Analysis failed: ${result.message}`, 'error');
                this.resetAnalysis();
            }
        } catch (error) {
            this.showStatus('analyzeStatus', `🔌 Connection failed: ${error.message}`, 'error');
            this.resetAnalysis();
        }
    }

    async processRequirement() {
        if (this.isProcessing) return;

        const requirementText = document.getElementById('requirementText').value.trim();
        if (!requirementText) {
            this.showStatus('requirementStatus', 'Please enter a requirement description', 'error');
            return;
        }

        this.isProcessing = true;
        this.setButtonState('processBtn', true, '⚡ Processing...');
        this.showStatus('requirementStatus', '🧠 Analyzing requirement and mapping to code...', 'info');

        try {
            const response = await fetch('/api/requirement', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({ requirement: requirementText })
            });

            const result = await response.json();

            if (result.success) {
                this.showStatus('requirementStatus', '✅ Requirement processed successfully! Check the cc_output folder for the technical solution.', 'success');
                // Could also display some preview here
            } else {
                this.showStatus('requirementStatus', `❌ Processing failed: ${result.error}`, 'error');
            }
        } catch (error) {
            this.showStatus('requirementStatus', `🔌 Connection failed: ${error.message}`, 'error');
        } finally {
            this.isProcessing = false;
            this.setButtonState('processBtn', false, '⚡ Generate Technical Solution');
        }
    }

    async searchFunctions() {
        if (this.isProcessing) return;

        const domainContext = document.getElementById('domainContext').value;
        const intentClassification = document.getElementById('intentClassification').value;

        if (!domainContext && !intentClassification) {
            this.showStatus('searchStatus', 'Please select at least one search criteria', 'error');
            return;
        }

        this.isProcessing = true;
        this.setButtonState('searchBtn', true, '🔍 Searching...');
        this.showStatus('searchStatus', '🔍 Searching for functions...', 'info');

        try {
            const response = await fetch('/api/semantic-search', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({ 
                    domain_context: domainContext,
                    intent_classification: intentClassification 
                })
            });

            const result = await response.json();

            if (result.success) {
                this.displaySearchResults(result);
                this.showStatus('searchStatus', `✅ Found ${result.count} functions matching your criteria`, 'success');
            } else {
                this.showStatus('searchStatus', `❌ Search failed: ${result.error}`, 'error');
            }
        } catch (error) {
            this.showStatus('searchStatus', `🔌 Connection failed: ${error.message}`, 'error');
        } finally {
            this.isProcessing = false;
            this.setButtonState('searchBtn', false, '🔍 Search Functions');
        }
    }

    async generateSolution() {
        if (this.isProcessing) return;

        const requirementText = document.getElementById('solutionRequirement').value.trim();
        if (!requirementText) {
            this.showStatus('solutionStatus', 'Please enter a detailed requirement description', 'error');
            return;
        }

        this.isProcessing = true;
        this.setButtonState('generateBtn', true, '🎯 Generating...');
        this.showStatus('solutionStatus', '🧠 Generating comprehensive technical solution...', 'info');

        try {
            const response = await fetch('/api/generate-solution', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({ requirement: requirementText })
            });

            const result = await response.json();

            if (result.success && result.solution) {
                this.displaySolution(result.solution);
                this.showStatus('solutionStatus', '✅ Technical solution generated successfully!', 'success');
            } else {
                this.showStatus('solutionStatus', `❌ Generation failed: ${result.error}`, 'error');
            }
        } catch (error) {
            this.showStatus('solutionStatus', `🔌 Connection failed: ${error.message}`, 'error');
        } finally {
            this.isProcessing = false;
            this.setButtonState('generateBtn', false, '🎯 Generate Complete Solution');
        }
    }

    displaySearchResults(result) {
        const resultsDiv = document.getElementById('searchResults');
        resultsDiv.innerHTML = '';

        if (result.count === 0) {
            resultsDiv.innerHTML = '<p>No functions found matching your criteria. Try different search parameters.</p>';
            resultsDiv.style.display = 'block';
            return;
        }

        const html = `
            <h3>🔍 Search Results (${result.count} functions found)</h3>
            ${result.functions.map(func => this.createFunctionCard(func)).join('')}
        `;

        resultsDiv.innerHTML = html;
        resultsDiv.style.display = 'block';
    }

    createFunctionCard(func) {
        const semantic = func.semantic_analysis || {};
        const keywords = semantic.domain_keywords || [];
        
        return `
            <div class="function-card">
                <h4>📦 ${func.name}</h4>
                <div class="function-meta">
                    <strong>Package:</strong> ${func.package || 'Unknown'} | 
                    <strong>File:</strong> ${func.file || 'Unknown'} | 
                    <strong>Complexity:</strong> ${func.complexity || 'N/A'}
                </div>
                ${semantic.conceptual_purpose ? `
                    <div class="function-purpose">
                        <strong>Purpose:</strong> ${semantic.conceptual_purpose}
                    </div>
                ` : ''}
                ${semantic.intent_classification ? `
                    <div style="margin-top: 8px;">
                        <strong>Classification:</strong> 
                        <span style="background: #e9ecef; padding: 2px 6px; border-radius: 3px; font-size: 12px;">
                            ${semantic.intent_classification}
                        </span>
                    </div>
                ` : ''}
                ${keywords.length > 0 ? `
                    <div class="keywords">
                        <strong>Keywords:</strong><br>
                        ${keywords.map(kw => `<span class="keyword">${kw}</span>`).join('')}
                    </div>
                ` : ''}
            </div>
        `;
    }

    displaySolution(solution) {
        const displayDiv = document.getElementById('solutionDisplay');
        
        const html = `
            <h3>📋 ${solution.title}</h3>
            
            <div style="margin-bottom: 25px;">
                <h4>📝 Summary</h4>
                <p>${solution.summary}</p>
            </div>

            <div style="margin-bottom: 25px;">
                <h4>🔧 Technical Approach</h4>
                <p>${solution.technical_approach}</p>
            </div>

            ${solution.implementation_plan && solution.implementation_plan.length > 0 ? `
                <div style="margin-bottom: 25px;">
                    <h4>📋 Implementation Plan</h4>
                    ${solution.implementation_plan.map(step => `
                        <div class="implementation-step">
                            <h5>${step.order}. ${step.title}</h5>
                            <p><strong>Effort:</strong> ${step.effort}</p>
                            <p>${step.description}</p>
                            ${step.files && step.files.length > 0 ? `
                                <p><strong>Files:</strong> ${step.files.join(', ')}</p>
                            ` : ''}
                            ${step.functions && step.functions.length > 0 ? `
                                <p><strong>Functions:</strong> ${step.functions.join(', ')}</p>
                            ` : ''}
                        </div>
                    `).join('')}
                </div>
            ` : ''}

            ${solution.risk_assessment && solution.risk_assessment.length > 0 ? `
                <div style="margin-bottom: 25px;">
                    <h4>⚠️ Risk Assessment</h4>
                    ${solution.risk_assessment.map(risk => `
                        <div class="risk-item risk-${risk.impact}">
                            <h5>${risk.type} Risk: ${risk.description}</h5>
                            <p><strong>Impact:</strong> ${risk.impact}</p>
                            <p><strong>Mitigation:</strong> ${risk.mitigation}</p>
                        </div>
                    `).join('')}
                </div>
            ` : ''}

            <div style="text-align: center; margin-top: 30px; padding-top: 20px; border-top: 1px solid #dee2e6;">
                <small style="color: #6c757d;">
                    Generated at ${new Date(solution.generated_at).toLocaleString()} by Semantic Go Analyzer
                </small>
            </div>
        `;

        displayDiv.innerHTML = html;
        displayDiv.style.display = 'block';
    }

    pollAnalysisProgress() {
        const pollInterval = setInterval(async () => {
            try {
                const response = await fetch('/api/progress');
                if (response.ok) {
                    const progress = await response.json();
                    this.updateProgress(progress);
                    
                    if (progress.is_complete) {
                        clearInterval(pollInterval);
                        this.completeAnalysis();
                    }
                }
            } catch (error) {
                // Continue polling on error
                console.log('Polling error:', error);
            }
        }, 3000);

        // Stop polling after 10 minutes
        setTimeout(() => {
            clearInterval(pollInterval);
            if (this.isProcessing) {
                this.showStatus('analyzeStatus', '⏰ Analysis is taking longer than expected. Check server logs.', 'error');
                this.resetAnalysis();
            }
        }, 600000);
    }

    updateProgress(progress) {
        const stageMap = {
            'cloning': 'step-clone',
            'connecting': 'step-parse', 
            'parsing': 'step-parse',
            'semantic_analysis': 'step-semantic',
            'storing': 'step-store'
        };

        const currentStepId = stageMap[progress.stage];
        if (currentStepId) {
            // Mark all previous steps as completed
            const steps = document.querySelectorAll('.step');
            let foundCurrent = false;
            
            steps.forEach(step => {
                if (step.id === currentStepId) {
                    foundCurrent = true;
                    step.classList.add('active');
                    step.classList.remove('completed');
                } else if (!foundCurrent) {
                    step.classList.add('completed');
                    step.classList.remove('active');
                } else {
                    step.classList.remove('active', 'completed');
                }
            });
        }

        const progressText = document.getElementById('progressText');
        if (progressText) {
            progressText.textContent = progress.message || 'Processing...';
        }
    }

    completeAnalysis() {
        const steps = document.querySelectorAll('.step');
        steps.forEach(step => {
            step.classList.add('completed');
            step.classList.remove('active');
        });

        this.showStatus('analyzeStatus', '🎉 Analysis completed! Repository is now ready for semantic queries.', 'success');
        this.resetAnalysis();
    }

    showProgress() {
        const progressDiv = document.getElementById('analyzeProgress');
        if (progressDiv) {
            progressDiv.style.display = 'block';
        }
    }

    hideProgress() {
        const progressDiv = document.getElementById('analyzeProgress');
        if (progressDiv) {
            progressDiv.style.display = 'none';
        }
    }

    resetAnalysis() {
        this.isProcessing = false;
        this.setButtonState('analyzeBtn', false, '🚀 Start Semantic Analysis');
        this.hideProgress();
    }

    setButtonState(buttonId, disabled, text) {
        const button = document.getElementById(buttonId);
        if (button) {
            button.disabled = disabled;
            button.textContent = text;
        }
    }

    showStatus(statusId, message, type) {
        const statusDiv = document.getElementById(statusId);
        if (statusDiv) {
            statusDiv.textContent = message;
            statusDiv.className = `status ${type}`;
            statusDiv.style.display = 'block';

            // Auto-hide success messages after 5 seconds
            if (type === 'success') {
                setTimeout(() => {
                    statusDiv.style.display = 'none';
                }, 5000);
            }
        }
    }

    validateGitHubUrl(url) {
        const githubRegex = /^https:\/\/github\.com\/[a-zA-Z0-9._-]+\/[a-zA-Z0-9._-]+\/?$/;
        return githubRegex.test(url);
    }
}

// Debug function for testing
window.debugTest = function() {
    console.log('🐛 Debug test button clicked!');
    alert('Debug test - JavaScript is working!');
    
    if (window.semanticAnalyzer) {
        console.log('✅ SemanticAnalyzer instance found');
        window.semanticAnalyzer.showStatus('analyzeStatus', '🐛 Debug test - showing status!', 'info');
        window.semanticAnalyzer.showProgress();
    } else {
        console.error('❌ SemanticAnalyzer instance not found');
        alert('SemanticAnalyzer not initialized!');
    }
};

// Initialize when DOM is loaded
document.addEventListener('DOMContentLoaded', () => {
    console.log('🌐 DOM loaded, initializing Semantic Analyzer...');
    try {
        window.semanticAnalyzer = new SemanticAnalyzer();
        console.log('✅ SemanticAnalyzer initialized successfully');
    } catch (error) {
        console.error('❌ Failed to initialize SemanticAnalyzer:', error);
    }
});