import React from 'react'
import ReactECharts from 'echarts-for-react'

interface PieChartProps {
  data: Array<{ [key: string]: any }>
  nameKey: string
  valueKey: string
  title?: string
}

export const PieChart: React.FC<PieChartProps> = ({ data, nameKey, valueKey, title }) => {
  const pieData = data.map((item) => ({ name: String(item[nameKey]), value: Number(item[valueKey]) || 0 }))

  const option = {
    title: title ? { text: title, left: 'center', textStyle: { fontSize: 14 } } : undefined,
    tooltip: { trigger: 'item' },
    series: [
      {
        type: 'pie',
        radius: ['40%', '70%'],
        data: pieData,
        emphasis: {
          itemStyle: {
            shadowBlur: 10,
            shadowOffsetX: 0,
            shadowColor: 'rgba(0, 0, 0, 0.5)',
          },
        },
      },
    ],
  }

  return <ReactECharts option={option} style={{ height: '100%', width: '100%' }} />
}

export default PieChart
