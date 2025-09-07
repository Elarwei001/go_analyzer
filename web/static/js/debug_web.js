// Debug script for testing the web interface
const puppeteer = require('puppeteer');

async function debugWebInterface() {
    console.log('🚀 Launching browser to debug web interface...');
    
    // Launch browser with debugging enabled
    const browser = await puppeteer.launch({
        headless: false,
        devtools: true,
        args: ['--remote-debugging-port=9222']
    });
    
    const page = await browser.newPage();
    
    // Set up console logging to capture JavaScript errors
    page.on('console', (msg) => {
        console.log('🖥️  Browser Console:', msg.type(), msg.text());
    });
    
    page.on('pageerror', (error) => {
        console.error('❌ Page Error:', error.message);
    });
    
    console.log('🌐 Navigating to http://localhost:8081...');
    await page.goto('http://localhost:8081');
    
    // Wait for the page to load
    await page.waitForSelector('#analyzeForm', { timeout: 5000 });
    console.log('✅ Page loaded successfully');
    
    // Fill in the repository URL
    await page.type('#repoUrl', 'https://github.com/kubernetes/kubernetes');
    console.log('📝 Filled repository URL');
    
    // Click the analyze button
    console.log('🔘 Clicking Start Semantic Analysis button...');
    await page.click('#analyzeBtn');
    
    // Wait a moment to see immediate feedback
    await page.waitForTimeout(2000);
    
    // Check if progress is visible
    const progressVisible = await page.evaluate(() => {
        const progressDiv = document.getElementById('analyzeProgress');
        return progressDiv && progressDiv.style.display !== 'none';
    });
    
    console.log('📊 Progress visible:', progressVisible);
    
    // Check button state
    const buttonText = await page.evaluate(() => {
        const btn = document.getElementById('analyzeBtn');
        return btn ? btn.textContent : 'Button not found';
    });
    
    console.log('🔘 Button text:', buttonText);
    
    // Check status message
    const statusText = await page.evaluate(() => {
        const status = document.getElementById('analyzeStatus');
        return status ? status.textContent : 'Status not found';
    });
    
    console.log('📝 Status text:', statusText);
    
    // Monitor progress for 30 seconds
    console.log('⏱️  Monitoring progress for 30 seconds...');
    
    for (let i = 0; i < 10; i++) {
        await page.waitForTimeout(3000);
        
        const currentProgress = await page.evaluate(() => {
            const progressText = document.getElementById('progressText');
            const steps = Array.from(document.querySelectorAll('.step')).map(step => ({
                id: step.id,
                classes: step.className
            }));
            
            return {
                progressText: progressText ? progressText.textContent : 'N/A',
                steps: steps
            };
        });
        
        console.log(`📊 Progress check ${i + 1}:`, currentProgress);
    }
    
    console.log('🔚 Debug session complete. Keeping browser open for manual inspection...');
    
    // Keep browser open for manual inspection
    // await browser.close();
}

// Run the debug function
debugWebInterface().catch(error => {
    console.error('❌ Debug failed:', error);
});