import React from 'react'
import ReactECharts from 'echarts-for-react'

interface BarChartProps {
  data: Array<{ [key: string]: any }>
  xAxisKey: string
  yAxisKey: string
  title?: string
}

export const BarChart: React.FC<BarChartProps> = ({ data, xAxisKey, yAxisKey, title }) => {
  const xData = data.map((item) => item[xAxisKey])
  const yData = data.map((item) => item[yAxisKey])

  const option = {
    title: title ? { text: title, left: 'center', textStyle: { fontSize: 14 } } : undefined,
    tooltip: { trigger: 'axis' },
    xAxis: {
      type: 'category',
      data: xData,
      axisLabel: { rotate: xData.length > 10 ? 45 : 0 },
    },
    yAxis: { type: 'value' },
    series: [
      {
        data: yData,
        type: 'bar',
        itemStyle: { borderRadius: [4, 4, 0, 0] },
      },
    ],
    grid: { left: '10%', right: '10%', bottom: '15%', top: title ? '15%' : '10%' },
  }

  return <ReactECharts option={option} style={{ height: '100%', width: '100%' }} />
}

export default BarChart
