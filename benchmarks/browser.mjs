import { chromium } from '../web/node_modules/playwright/index.mjs'
import { createInterface } from 'node:readline'

const browser=await chromium.launch()
try {
  const page=await browser.newPage({viewport:{width:1340,height:800},hasTouch:true})
  page.setDefaultTimeout(12000)
  for await(const line of createInterface({input:process.stdin})) {
    if(line==='stop') break
    await page.goto(line,{waitUntil:'domcontentloaded'})
    await page.waitForSelector('.connection:not(.offline)')
    if(await page.locator('.pad').count()!==12) throw new Error('incomplete deck')
    console.log(browser.version())
  }
} finally { await browser.close() }
