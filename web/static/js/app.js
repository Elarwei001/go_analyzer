class GoAnalyzer {
    constructor() {
        this.isAnalyzing = false;
        this.currentData = null;
        this.init();
    }

    init() {
        console.log('🚀 Initializing GoAnalyzer...');
        this.bindEvents();
        this.loadPackages();
        this.testButtonAccess();
    }
    
    testButtonAccess() {
        console.log('🧪 Testing button access...');
        const btn = document.getElementById('analyzeBtn');
        if (btn) {
            console.log('✅ Button found:', btn);
            btn.style.border = '3px solid red'; // Visual test
            setTimeout(() => {
                btn.style.border = ''; // Remove after 2 seconds
            }, 2000);
        } else {
            console.error('❌ Button not found!');
        }
    }

    bindEvents() {
        console.log('🔧 Binding events...');
        
        // Test basic button click first
        const analyzeBtn = document.getElementById('analyzeBtn');
        if (analyzeBtn) {
            console.log('✅ Found analyze button');
            analyzeBtn.addEventListener('click', (e) => {
                console.log('🖱️ Button clicked!');
                e.preventDefault();
                this.analyzeRepository();
            });
        } else {
            console.error('❌ Analyze button not found!');
        }
        
        // Form submission
        const analyzeForm = document.getElementById('analyzeForm');
        if (analyzeForm) {
            console.log('✅ Found analyze form');
            analyzeForm.addEventListener('submit', (e) => {
                console.log('📝 Form submitted!');
                e.preventDefault();
                this.analyzeRepository();
            });
        } else {
            console.error('❌ Analyze form not found!');
        }

        // Controls
        document.getElementById('refreshGraph').addEventListener('click', () => {
            this.refreshGraph();
        });

        document.getElementById('packageFilter').addEventListener('change', () => {
            this.refreshGraph();
        });

        document.getElementById('nodeLimit').addEventListener('change', () => {
            this.refreshGraph();
        });

        // Query execution
        document.getElementById('executeQuery').addEventListener('click', () => {
            this.executeQuery();
        });

        // Example query buttons
        document.querySelectorAll('.example-btn').forEach(btn => {
            btn.addEventListener('click', (e) => {
                const query = e.target.dataset.query;
                document.getElementById('cypherQuery').value = query;
            });
        });
    }

    async analyzeRepository() {
        console.log('🚀 analyzeRepository() called');
        
        if (this.isAnalyzing) {
            console.log('Analysis already in progress...');
            return;
        }

        const repoUrl = document.getElementById('repoUrl').value.trim();
        console.log('Analyzing repository:', repoUrl);
        
        if (!repoUrl) {
            this.showStatus('Please enter a repository URL to get started! 🚀', 'error');
            return;
        }

        if (!utils.validateGitHubUrl(repoUrl)) {
            this.showStatus('Please enter a valid GitHub URL (e.g., https://github.com/owner/repo) 📝', 'error');
            return;
        }

        // Immediately show feedback
        this.setAnalyzing(true);
        this.showStatus('🚀 Starting analysis... This might take a few minutes! ⏳', 'info');
        this.showProgressIndicator();
        
        // Add a small delay to ensure the UI updates are visible
        await new Promise(resolve => setTimeout(resolve, 100));

        try {
            console.log('Sending API request to /api/analyze...');
            const response = await fetch('/api/analyze', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({ repo_url: repoUrl })
            });

            console.log('Response status:', response.status);
            
            if (!response.ok) {
                throw new Error(`HTTP error! status: ${response.status}`);
            }

            const result = await response.json();
            console.log('API response:', result);

            if (result.success) {
                this.showStatus('🎉 Analysis started successfully! We\'re diving deep into your code... 🕵️‍♂️', 'success');
                this.animateProgress();
                this.pollAnalysisStatus();
            } else {
                this.showStatus(`😔 Analysis failed: ${result.message} 💔`, 'error');
                this.setAnalyzing(false);
                this.hideProgressIndicator();
            }
        } catch (error) {
            console.error('Analysis error:', error);
            this.showStatus(`🔌 Connection failed! Error: ${error.message}. Please check if the server is running and try again!`, 'error');
            this.setAnalyzing(false);
            this.hideProgressIndicator();
        }
    }

    pollAnalysisStatus() {
        // Poll for completion by trying to refresh the graph every 5 seconds
        const pollInterval = setInterval(() => {
            this.refreshGraph().then((hasData) => {
                if (hasData) {
                    clearInterval(pollInterval);
                    this.completeProgress();
                    this.showStatus('Analysis completed! Your beautiful code graph is ready to explore! 🎨✨', 'success');
                    this.setAnalyzing(false);
                    this.loadPackages(); // Reload packages dropdown
                }
            }).catch(() => {
                // Continue polling on error
            });
        }, 5000);

        // Stop polling after 5 minutes
        setTimeout(() => {
            clearInterval(pollInterval);
        }, 300000);
    }

    async refreshGraph() {
        const packageFilter = document.getElementById('packageFilter').value;
        const nodeLimit = document.getElementById('nodeLimit').value;

        try {
            const params = new URLSearchParams({
                limit: nodeLimit
            });
            
            if (packageFilter) {
                params.append('package', packageFilter);
            }

            const response = await fetch(`/api/graph?${params}`);
            const data = await response.json();

            if (data && data.nodes && data.links) {
                this.currentData = data;
                window.graphVisualization.updateGraph(data);
                this.updateGraphInfo(data);
                return data.nodes.length > 0;
            }
            return false;
        } catch (error) {
            console.error('Failed to load graph data:', error);
            this.showStatus('Hmm, having trouble loading the graph data. Try refreshing! 🔄', 'error');
            return false;
        }
    }

    async loadPackages() {
        try {
            const response = await fetch('/api/packages');
            const packages = await response.json();
            
            const select = document.getElementById('packageFilter');
            // Clear existing options except "All Packages"
            while (select.children.length > 1) {
                select.removeChild(select.lastChild);
            }
            
            packages.forEach(pkg => {
                const option = document.createElement('option');
                option.value = pkg;
                option.textContent = pkg;
                select.appendChild(option);
            });
        } catch (error) {
            console.error('Failed to load packages:', error);
        }
    }

    async executeQuery() {
        const query = document.getElementById('cypherQuery').value.trim();
        if (!query) {
            this.showStatus('Please enter a query', 'error');
            return;
        }

        const executeBtn = document.getElementById('executeQuery');
        const originalText = executeBtn.textContent;
        executeBtn.textContent = 'Executing...';
        executeBtn.disabled = true;

        try {
            const response = await fetch('/api/query', {
                method: 'POST',
                headers: {
                    'Content-Type': 'application/json',
                },
                body: JSON.stringify({ query })
            });

            const result = await response.json();
            this.displayQueryResults(result);

        } catch (error) {
            console.error('Query execution error:', error);
            this.showStatus('Failed to execute query', 'error');
        } finally {
            executeBtn.textContent = originalText;
            executeBtn.disabled = false;
        }
    }

    displayQueryResults(result) {
        const resultsDiv = document.getElementById('queryResults');
        const contentDiv = document.getElementById('resultsContent');

        if (result.success) {
            contentDiv.textContent = JSON.stringify(result.data, null, 2);
            resultsDiv.style.display = 'block';
        } else {
            contentDiv.textContent = `Error: ${result.error}`;
            resultsDiv.style.display = 'block';
        }
    }

    updateGraphInfo(data) {
        document.getElementById('nodeCount').textContent = data.nodes.length;
        document.getElementById('edgeCount').textContent = data.links.length;
        
        const packages = new Set(data.nodes.map(node => node.package));
        document.getElementById('packageCount').textContent = packages.size;
    }

    setAnalyzing(analyzing) {
        console.log('Setting analyzing state:', analyzing);
        this.isAnalyzing = analyzing;
        const btn = document.getElementById('analyzeBtn');
        const spinner = btn.querySelector('.spinner');
        const text = btn.querySelector('.btn-text');

        if (!btn || !text) {
            console.error('Button elements not found!');
            return;
        }

        btn.disabled = analyzing;
        
        if (spinner) {
            spinner.style.display = analyzing ? 'inline-block' : 'none';
        }
        
        text.textContent = analyzing ? '🔍 Analyzing Magic...' : '✨ Analyze Repository';
        
        if (analyzing) {
            btn.style.background = 'linear-gradient(135deg, #ffa726 0%, #ff7043 100%)';
            btn.style.boxShadow = '0 4px 15px rgba(255, 167, 38, 0.4)';
            btn.style.transform = 'translateY(-1px)';
        } else {
            btn.style.background = '';
            btn.style.boxShadow = '';
            btn.style.transform = '';
        }
        
        console.log('Button state updated - disabled:', btn.disabled, 'text:', text.textContent);
    }

    showStatus(message, type = 'info') {
        console.log('Showing status:', type, message);
        const statusDiv = document.getElementById('status');
        
        if (!statusDiv) {
            console.error('Status div not found!');
            return;
        }
        
        // Add friendly prefixes based on type - but don't double up
        let friendlyMessage = message;
        if (!message.includes('🎉') && !message.includes('😔') && !message.includes('✨')) {
            switch(type) {
                case 'success':
                    friendlyMessage = `🎉 ${message}`;
                    break;
                case 'error':
                    friendlyMessage = `😔 ${message}`;
                    break;
                case 'info':
                    friendlyMessage = `✨ ${message}`;
                    break;
            }
        }
        
        statusDiv.textContent = friendlyMessage;
        statusDiv.className = `status-message status-${type}`;
        statusDiv.style.display = 'block';
        statusDiv.style.opacity = '1';

        console.log('Status displayed:', friendlyMessage);

        // Auto-hide success messages after 8 seconds (longer to read)
        if (type === 'success' && !message.includes('Analysis completed')) {
            setTimeout(() => {
                statusDiv.style.opacity = '0';
                setTimeout(() => {
                    statusDiv.style.display = 'none';
                    statusDiv.style.opacity = '1';
                }, 300);
            }, 8000);
        }
    }

    showProgressIndicator() {
        const progressContainer = document.getElementById('progressContainer');
        if (progressContainer) {
            progressContainer.style.display = 'block';
            console.log('Progress indicator shown');
        }
    }

    hideProgressIndicator() {
        const progressContainer = document.getElementById('progressContainer');
        if (progressContainer) {
            progressContainer.style.display = 'none';
            console.log('Progress indicator hidden');
        }
    }

    animateProgress() {
        const progressFill = document.querySelector('.progress-fill');
        const steps = document.querySelectorAll('.progress-step');
        
        if (!progressFill) return;
        
        // Animate progress bar to 25% immediately
        progressFill.style.width = '25%';
        
        // Animate through steps
        let currentStep = 0;
        const stepInterval = setInterval(() => {
            if (currentStep < steps.length) {
                // Complete previous step
                if (currentStep > 0) {
                    steps[currentStep - 1].classList.remove('active');
                    steps[currentStep - 1].classList.add('completed');
                }
                
                // Activate current step
                if (steps[currentStep]) {
                    steps[currentStep].classList.add('active');
                }
                
                // Update progress bar
                const progress = ((currentStep + 1) / steps.length) * 100;
                progressFill.style.width = progress + '%';
                
                currentStep++;
            } else {
                clearInterval(stepInterval);
            }
        }, 3000); // Change step every 3 seconds
        
        // Store interval for potential cleanup
        this.progressInterval = stepInterval;
    }

    completeProgress() {
        if (this.progressInterval) {
            clearInterval(this.progressInterval);
        }
        
        const progressFill = document.querySelector('.progress-fill');
        const steps = document.querySelectorAll('.progress-step');
        
        if (progressFill) {
            progressFill.style.width = '100%';
        }
        
        steps.forEach(step => {
            step.classList.remove('active');
            step.classList.add('completed');
        });
        
        // Hide after a moment
        setTimeout(() => {
            this.hideProgressIndicator();
        }, 2000);
    }
}

// Utility functions
const utils = {
    debounce(func, wait) {
        let timeout;
        return function executedFunction(...args) {
            const later = () => {
                clearTimeout(timeout);
                func(...args);
            };
            clearTimeout(timeout);
            timeout = setTimeout(later, wait);
        };
    },

    formatFileSize(bytes) {
        if (bytes === 0) return '0 Bytes';
        const k = 1024;
        const sizes = ['Bytes', 'KB', 'MB', 'GB'];
        const i = Math.floor(Math.log(bytes) / Math.log(k));
        return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
    },

    validateGitHubUrl(url) {
        const githubRegex = /^https:\/\/github\.com\/[a-zA-Z0-9._-]+\/[a-zA-Z0-9._-]+\/?$/;
        return githubRegex.test(url);
    }
};

// Initialize the application when DOM is loaded
document.addEventListener('DOMContentLoaded', () => {
    console.log('🌐 DOM Content Loaded - Initializing GoAnalyzer...');
    try {
        window.analyzer = new GoAnalyzer();
        console.log('✅ GoAnalyzer initialized successfully');
    } catch (error) {
        console.error('❌ Failed to initialize GoAnalyzer:', error);
    }
});

// Also try window load as backup
window.addEventListener('load', () => {
    console.log('🔄 Window Load - Double-checking initialization...');
    if (!window.analyzer) {
        console.log('🚨 Analyzer not found, attempting to initialize again...');
        try {
            window.analyzer = new GoAnalyzer();
            console.log('✅ GoAnalyzer initialized on window load');
        } catch (error) {
            console.error('❌ Failed to initialize GoAnalyzer on window load:', error);
        }
    }
});