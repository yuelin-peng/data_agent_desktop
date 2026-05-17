import React from 'react'

interface ButtonProps extends React.ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: 'primary' | 'secondary' | 'ghost' | 'danger' | 'outline'
  size?: 'sm' | 'md' | 'lg' | 'icon'
}

export const Button = React.forwardRef<HTMLButtonElement, ButtonProps>(
  ({ variant = 'primary', size = 'md', className = '', children, ...props }, ref) => {
    const baseStyles = 'inline-flex items-center justify-center font-medium transition-all duration-150 ease-smooth focus:outline-none focus:ring-2 focus:ring-primary-500/30 focus:ring-offset-0 disabled:opacity-40 disabled:pointer-events-none active:scale-[0.98]'

    const variants = {
      primary: 'bg-primary-600 text-white hover:bg-primary-700 shadow-soft hover:shadow-md',
      secondary: 'bg-slate-100 text-slate-700 hover:bg-slate-200',
      ghost: 'text-slate-500 hover:bg-slate-100 hover:text-slate-900',
      danger: 'bg-red-50 text-red-600 hover:bg-red-100 hover:text-red-700',
      outline: 'border border-slate-200 bg-white text-slate-700 hover:bg-slate-50 hover:border-slate-300'
    }

    const sizes = {
      sm: 'h-8 px-3 text-xs rounded-lg gap-1.5',
      md: 'h-9 px-4 text-sm rounded-lg gap-2',
      lg: 'h-11 px-6 text-sm rounded-xl gap-2',
      icon: 'h-9 w-9 p-0 rounded-lg'
    }

    return (
      <button
        ref={ref}
        className={`${baseStyles} ${variants[variant]} ${sizes[size]} ${className}`}
        {...props}
      >
        {children}
      </button>
    )
  }
)
Button.displayName = 'Button'
