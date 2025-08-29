class GraphVisualization {
    constructor() {
        this.width = 0;
        this.height = 0;
        this.svg = null;
        this.simulation = null;
        this.nodes = [];
        this.links = [];
        this.tooltip = null;
        this.init();
    }

    init() {
        this.setupSVG();
        this.setupTooltip();
        this.setupSimulation();
        this.bindEvents();
    }

    setupSVG() {
        const container = document.getElementById('graph-container');
        const rect = container.getBoundingClientRect();
        this.width = rect.width - 4; // Account for border
        this.height = rect.height - 4;

        this.svg = d3.select('#graph')
            .attr('width', this.width)
            .attr('height', this.height);

        // Add zoom behavior
        const zoom = d3.zoom()
            .scaleExtent([0.1, 4])
            .on('zoom', (event) => {
                this.svg.select('.graph-group').attr('transform', event.transform);
            });

        this.svg.call(zoom);

        // Create main group for graph elements
        this.graphGroup = this.svg.append('g').attr('class', 'graph-group');

        // Add arrow markers for directed edges
        this.svg.append('defs').append('marker')
            .attr('id', 'arrowhead')
            .attr('viewBox', '-0 -5 10 10')
            .attr('refX', 20)
            .attr('refY', 0)
            .attr('orient', 'auto')
            .attr('markerWidth', 8)
            .attr('markerHeight', 8)
            .attr('xoverflow', 'visible')
            .append('path')
            .attr('d', 'M 0,-5 L 10 ,0 L 0,5')
            .attr('fill', '#999')
            .style('stroke', 'none');
    }

    setupTooltip() {
        this.tooltip = d3.select('#tooltip');
    }

    setupSimulation() {
        this.simulation = d3.forceSimulation()
            .force('link', d3.forceLink().id(d => d.id).distance(100))
            .force('charge', d3.forceManyBody().strength(-300))
            .force('center', d3.forceCenter(this.width / 2, this.height / 2))
            .force('collision', d3.forceCollide().radius(20));
    }

    bindEvents() {
        // Handle window resize
        window.addEventListener('resize', this.debounce(() => {
            this.handleResize();
        }, 250));
    }

    updateGraph(data) {
        if (!data || !data.nodes || !data.links) {
            this.clearGraph();
            return;
        }

        this.nodes = data.nodes.map(d => ({ ...d }));
        this.links = data.links.map(d => ({ ...d }));

        this.renderGraph();
    }

    renderGraph() {
        // Clear existing elements
        this.graphGroup.selectAll('*').remove();

        if (this.nodes.length === 0) {
            this.showEmptyState();
            return;
        }

        // Create links
        const link = this.graphGroup.append('g')
            .attr('class', 'links')
            .selectAll('line')
            .data(this.links)
            .join('line')
            .attr('class', 'link')
            .attr('marker-end', 'url(#arrowhead)')
            .style('stroke-width', d => Math.sqrt(d.value) || 1);

        // Create nodes
        const node = this.graphGroup.append('g')
            .attr('class', 'nodes')
            .selectAll('circle')
            .data(this.nodes)
            .join('circle')
            .attr('class', d => this.getNodeClass(d))
            .attr('r', d => this.getNodeRadius(d))
            .call(this.drag());

        // Add labels
        const labels = this.graphGroup.append('g')
            .attr('class', 'labels')
            .selectAll('text')
            .data(this.nodes)
            .join('text')
            .attr('class', 'node-label')
            .text(d => this.getNodeLabel(d))
            .attr('dy', 4);

        // Add event handlers
        node
            .on('mouseover', (event, d) => this.showTooltip(event, d))
            .on('mouseout', () => this.hideTooltip())
            .on('click', (event, d) => this.handleNodeClick(event, d));

        // Update simulation
        this.simulation.nodes(this.nodes);
        this.simulation.force('link').links(this.links);

        // Set up tick function
        this.simulation.on('tick', () => {
            link
                .attr('x1', d => d.source.x)
                .attr('y1', d => d.source.y)
                .attr('x2', d => d.target.x)
                .attr('y2', d => d.target.y);

            node
                .attr('cx', d => d.x)
                .attr('cy', d => d.y);

            labels
                .attr('x', d => d.x)
                .attr('y', d => d.y + 25);
        });

        // Restart simulation
        this.simulation.alpha(1).restart();
    }

    getNodeClass(node) {
        let className = 'node';
        if (node.is_exported) {
            className += ' exported';
        } else if (node.is_method) {
            className += ' method';
        } else {
            className += ' unexported';
        }
        return className;
    }

    getNodeRadius(node) {
        const baseRadius = 8;
        const complexityFactor = Math.min(node.complexity || 1, 10) / 10;
        return baseRadius + (complexityFactor * 8);
    }

    getNodeLabel(node) {
        const name = node.name || '';
        if (name.length > 12) {
            return name.substring(0, 10) + '...';
        }
        return name;
    }

    showTooltip(event, node) {
        const typeIcon = node.is_method ? '⚙️' : (node.is_exported ? '🌟' : '🔒');
        const complexityEmoji = this.getComplexityEmoji(node.complexity);
        
        const html = `
            <div style="font-weight: bold; margin-bottom: 8px;">
                ${typeIcon} ${node.name}
            </div>
            <div style="margin-bottom: 4px;">📦 ${node.package}</div>
            <div style="margin-bottom: 4px;">📄 ${node.file}</div>
            <div style="margin-bottom: 4px;">🏷️ ${node.is_method ? 'Method' : 'Function'}</div>
            <div style="margin-bottom: 4px;">👁️ ${node.is_exported ? 'Public' : 'Private'}</div>
            <div>${complexityEmoji} Complexity: ${node.complexity || 'Simple'}</div>
        `;

        this.tooltip
            .html(html)
            .classed('visible', true)
            .style('left', (event.pageX + 15) + 'px')
            .style('top', (event.pageY - 10) + 'px');
    }

    getComplexityEmoji(complexity) {
        if (!complexity || complexity <= 2) return '🟢';
        if (complexity <= 5) return '🟡';
        if (complexity <= 10) return '🟠';
        return '🔴';
    }

    hideTooltip() {
        this.tooltip.classed('visible', false);
    }

    handleNodeClick(event, node) {
        console.log('Node clicked:', node);
        // Could implement node selection, filtering, or detail view
        this.highlightConnectedNodes(node);
    }

    highlightConnectedNodes(selectedNode) {
        // Find connected nodes
        const connectedNodes = new Set([selectedNode.id]);
        const connectedLinks = [];

        this.links.forEach(link => {
            if (link.source.id === selectedNode.id) {
                connectedNodes.add(link.target.id);
                connectedLinks.push(link);
            }
            if (link.target.id === selectedNode.id) {
                connectedNodes.add(link.source.id);
                connectedLinks.push(link);
            }
        });

        // Update visual styles
        this.graphGroup.selectAll('.node')
            .style('opacity', d => connectedNodes.has(d.id) ? 1 : 0.3)
            .style('stroke-width', d => d.id === selectedNode.id ? 4 : 2);

        this.graphGroup.selectAll('.link')
            .style('opacity', d => connectedLinks.includes(d) ? 1 : 0.1);

        this.graphGroup.selectAll('.node-label')
            .style('opacity', d => connectedNodes.has(d.id) ? 1 : 0.3);

        // Reset after 3 seconds
        setTimeout(() => {
            this.resetHighlight();
        }, 3000);
    }

    resetHighlight() {
        this.graphGroup.selectAll('.node')
            .style('opacity', 1)
            .style('stroke-width', 2);

        this.graphGroup.selectAll('.link')
            .style('opacity', 0.6);

        this.graphGroup.selectAll('.node-label')
            .style('opacity', 1);
    }

    drag() {
        function dragstarted(event, d) {
            if (!event.active) this.simulation.alphaTarget(0.3).restart();
            d.fx = d.x;
            d.fy = d.y;
        }

        function dragged(event, d) {
            d.fx = event.x;
            d.fy = event.y;
        }

        function dragended(event, d) {
            if (!event.active) this.simulation.alphaTarget(0);
            d.fx = null;
            d.fy = null;
        }

        return d3.drag()
            .on('start', dragstarted.bind(this))
            .on('drag', dragged.bind(this))
            .on('end', dragended.bind(this));
    }

    clearGraph() {
        if (this.graphGroup) {
            this.graphGroup.selectAll('*').remove();
        }
        if (this.simulation) {
            this.simulation.stop();
        }
        this.showEmptyState();
    }

    showEmptyState() {
        // Create a friendly empty state with icon and message
        const emptyGroup = this.graphGroup.append('g')
            .attr('class', 'empty-state')
            .attr('transform', `translate(${this.width / 2}, ${this.height / 2})`);

        // Add a large icon
        emptyGroup.append('text')
            .attr('text-anchor', 'middle')
            .attr('fill', '#9ca3af')
            .attr('font-size', '48px')
            .attr('y', -20)
            .text('🔍');

        // Add main message
        emptyGroup.append('text')
            .attr('text-anchor', 'middle')
            .attr('fill', '#6b7280')
            .attr('font-size', '20px')
            .attr('font-weight', '600')
            .attr('y', 20)
            .text('No data yet!');

        // Add sub message
        emptyGroup.append('text')
            .attr('text-anchor', 'middle')
            .attr('fill', '#9ca3af')
            .attr('font-size', '16px')
            .attr('y', 45)
            .text('✨ Analyze a repository to see the magic happen ✨');
    }

    handleResize() {
        const container = document.getElementById('graph-container');
        const rect = container.getBoundingClientRect();
        
        this.width = rect.width - 4;
        this.height = rect.height - 4;

        this.svg
            .attr('width', this.width)
            .attr('height', this.height);

        if (this.simulation) {
            this.simulation
                .force('center', d3.forceCenter(this.width / 2, this.height / 2));
            this.simulation.alpha(0.3).restart();
        }
    }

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
    }
}

// Initialize graph visualization when DOM is loaded
document.addEventListener('DOMContentLoaded', () => {
    window.graphVisualization = new GraphVisualization();
});