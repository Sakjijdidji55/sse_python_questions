// static/js/tailwind.config.js
tailwind.config = {
    theme: {
        extend: {
            // 这里配置你项目的自定义颜色、字体等（如中山大学蓝色）
            colors: {
                'sysu-blue': '#045525',        // 校色主蓝
                'sysu-lightBlue': '#E6EDF7',   // 浅蓝辅助色
                'sysu-gray': '#F7F9FC',        // 浅灰背景色
                'sysu-darkBlue': '#126338'     // 深蓝渐变色
            },
            fontFamily: {
                sans: ['Inter', 'system-ui', 'sans-serif'], // 默认字体
            },
        }
    }
}