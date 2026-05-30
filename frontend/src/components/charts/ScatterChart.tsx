import React from 'react'
import ReactECharts from 'echarts-for-react'

interface ScatterChartProps {
  data: Array<{ [key: string]: any }>
  xAxisKey: string
  yAxisKey: string
  title?: string
}

export const ScatterChart: React.FC<ScatterChartProps> = ({ data, xAxisKey, yAxisKey, title }) => {
  const scatterData = data.map((item) => [item[xAxisKey], item[yAxisKey]])

  const option = {
    title: title ? { text: title, left: 'center', textStyle: { fontSize: 14 } } : undefined,
    tooltip: {
      trigger: 'item',
      formatter: (params: any) => `${xAxisKey}: ${params.data[0]}<br/>${yAxisKey}: ${params.data[1]}`,
    },
    xAxis: { type: 'value', name: xAxisKey },
    yAxis: { type: 'value', name: yAxisKey },
    series: [
      {
        data: scatterData,
        type: 'scatter',
        symbolSize: 10,
      },
    ],
    grid: { left: '15%', right: '10%', bottom: '15%', top: title ? '15%' : '10%' },
  }

  return <ReactECharts option={option} style={{ height: '100%', width: '100%' }} />
}

export default ScatterChart
