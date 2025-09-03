#!/usr/bin/env node

/**
 * 视频播放测试脚本
 * 演示如何播放存储在SRS中的录制视频
 */

const http = require('http');
const https = require('https');

// 配置
const config = {
    liveServiceHost: 'localhost:8098',
    srsHost: 'localhost:9000',
    streamKey: '10_1e76d60919da9f2b41421ff38c9d1511'
};

/**
 * 发送HTTP请求
 */
function makeRequest(url, method = 'GET', data = null) {
    return new Promise((resolve, reject) => {
        const urlObj = new URL(url);
        const options = {
            hostname: urlObj.hostname,
            port: urlObj.port,
            path: urlObj.pathname + urlObj.search,
            method: method,
            headers: {
                'Content-Type': 'application/json',
                'User-Agent': 'PlaybackTest/1.0'
            }
        };

        if (data) {
            const jsonData = JSON.stringify(data);
            options.headers['Content-Length'] = Buffer.byteLength(jsonData);
        }

        const req = http.request(options, (res) => {
            let responseData = '';
            res.on('data', (chunk) => {
                responseData += chunk;
            });
            res.on('end', () => {
                try {
                    const result = JSON.parse(responseData);
                    resolve({ status: res.statusCode, data: result });
                } catch (e) {
                    resolve({ status: res.statusCode, data: responseData });
                }
            });
        });

        req.on('error', (err) => {
            reject(err);
        });

        if (data) {
            req.write(JSON.stringify(data));
        }
        req.end();
    });
}

/**
 * 测试获取播放URL
 */
async function testGetPlaybackURL() {
    console.log('🎬 测试获取播放URL...');
    
    try {
        const url = `http://${config.liveServiceHost}/api/v1/live/playback/url?stream_key=${config.streamKey}&format=flv`;
        const response = await makeRequest(url);
        
        console.log('📡 响应状态:', response.status);
        console.log('📄 响应数据:', JSON.stringify(response.data, null, 2));
        
        if (response.status === 200 && response.data.code === 0) {
            console.log('✅ 播放URL获取成功!');
            console.log('🔗 FLV播放地址:', response.data.data.flv_url);
            console.log('🔗 主播放地址:', response.data.data.play_url);
        } else {
            console.log('❌ 播放URL获取失败');
        }
    } catch (error) {
        console.error('❌ 请求失败:', error.message);
    }
}

/**
 * 测试获取录制的视频信息
 */
async function testGetRecordedVideo() {
    console.log('\n📹 测试获取录制的视频信息...');
    
    try {
        const url = `http://${config.liveServiceHost}/api/v1/live/playback/recorded/${config.streamKey}`;
        const response = await makeRequest(url);
        
        console.log('📡 响应状态:', response.status);
        console.log('📄 响应数据:', JSON.stringify(response.data, null, 2));
        
        if (response.status === 200 && response.data.code === 0) {
            console.log('✅ 录制视频信息获取成功!');
            console.log('📁 文件路径:', response.data.data.file_path);
            console.log('🔗 播放地址:', response.data.data.play_url);
        } else {
            console.log('❌ 录制视频信息获取失败');
        }
    } catch (error) {
        console.error('❌ 请求失败:', error.message);
    }
}

/**
 * 测试列出录制的视频
 */
async function testListRecordedVideos() {
    console.log('\n📋 测试列出录制的视频...');
    
    try {
        const url = `http://${config.liveServiceHost}/api/v1/live/playback/recorded`;
        const response = await makeRequest(url);
        
        console.log('📡 响应状态:', response.status);
        console.log('📄 响应数据:', JSON.stringify(response.data, null, 2));
        
        if (response.status === 200 && response.data.code === 0) {
            console.log('✅ 录制视频列表获取成功!');
            console.log('📊 视频总数:', response.data.data.total);
            response.data.data.videos.forEach((video, index) => {
                console.log(`📹 视频 ${index + 1}:`, video.stream_key);
                console.log(`   🔗 播放地址: ${video.play_url}`);
            });
        } else {
            console.log('❌ 录制视频列表获取失败');
        }
    } catch (error) {
        console.error('❌ 请求失败:', error.message);
    }
}

/**
 * 测试直接访问SRS播放地址
 */
async function testDirectSRSPlayback() {
    console.log('\n🎥 测试直接访问SRS播放地址...');
    
    const srsPlayURL = `http://${config.srsHost}/record/live/${config.streamKey}.1756860496305.flv`;
    console.log('🔗 SRS播放地址:', srsPlayURL);
    
    try {
        const response = await makeRequest(srsPlayURL);
        console.log('📡 SRS响应状态:', response.status);
        
        if (response.status === 200) {
            console.log('✅ SRS视频文件可访问!');
        } else if (response.status === 404) {
            console.log('❌ SRS视频文件不存在');
        } else {
            console.log('⚠️  SRS响应异常:', response.status);
        }
    } catch (error) {
        console.error('❌ SRS访问失败:', error.message);
    }
}

/**
 * 生成播放器HTML
 */
function generatePlayerHTML() {
    const flvURL = `http://${config.srsHost}/record/live/${config.streamKey}.1756860496305.flv`;
    
    const html = `
<!DOCTYPE html>
<html>
<head>
    <title>视频播放器</title>
    <script src="https://cdn.jsdelivr.net/npm/flv.js@latest/dist/flv.min.js"></script>
</head>
<body>
    <h1>录制视频播放器</h1>
    <video id="videoElement" controls width="800" height="600"></video>
    <br>
    <button onclick="playVideo()">播放视频</button>
    <button onclick="pauseVideo()">暂停视频</button>
    
    <script>
        const videoElement = document.getElementById('videoElement');
        const flvPlayer = flvjs.createPlayer({
            type: 'flv',
            url: '${flvURL}'
        });
        
        flvPlayer.attachMediaElement(videoElement);
        
        function playVideo() {
            flvPlayer.load();
            flvPlayer.play();
        }
        
        function pauseVideo() {
            flvPlayer.pause();
        }
    </script>
</body>
</html>`;
    
    return html;
}

/**
 * 主函数
 */
async function main() {
    console.log('🚀 开始视频播放测试...\n');
    console.log('📋 测试配置:');
    console.log('   Live Service:', config.liveServiceHost);
    console.log('   SRS Server:', config.srsHost);
    console.log('   Stream Key:', config.streamKey);
    console.log('');
    
    // 测试API接口
    await testGetPlaybackURL();
    await testGetRecordedVideo();
    await testListRecordedVideos();
    
    // 测试直接访问SRS
    await testDirectSRSPlayback();
    
    // 生成播放器HTML
    console.log('\n🎬 生成播放器HTML...');
    const playerHTML = generatePlayerHTML();
    console.log('📄 播放器HTML已生成，保存为 player.html');
    
    // 保存HTML文件
    const fs = require('fs');
    fs.writeFileSync('player.html', playerHTML);
    console.log('✅ 播放器HTML已保存到 player.html');
    
    console.log('\n🎯 播放方式总结:');
    console.log('1. 直接播放地址:');
    console.log(`   http://${config.srsHost}/record/live/${config.streamKey}.1756860496305.flv`);
    console.log('');
    console.log('2. 使用播放器HTML:');
    console.log('   打开 player.html 文件在浏览器中播放');
    console.log('');
    console.log('3. 使用VLC等播放器:');
    console.log(`   打开网络流: http://${config.srsHost}/record/live/${config.streamKey}.1756860496305.flv`);
    console.log('');
    console.log('4. 使用ffplay:');
    console.log(`   ffplay http://${config.srsHost}/record/live/${config.streamKey}.1756860496305.flv`);
}

// 运行测试
main().catch(console.error);
