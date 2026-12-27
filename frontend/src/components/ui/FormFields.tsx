"use client";

import React from "react";

interface InputProps extends React.InputHTMLAttributes<HTMLInputElement> {
  label?: string;
  error?: string;
}

export function Input({
  label,
  error,
  id,
  className = "",
  ...props
}: InputProps) {
  return (
    <div className="space-y-1.5">
      {label && (
        <label
          htmlFor={id}
          className="block text-sm font-medium text-[#0F172A]"
        >
          {label}
        </label>
      )}
      <input
        id={id}
        className={`h-[44px] w-full rounded-[8px] border bg-white px-3.5 text-sm text-[#0F172A] placeholder:text-[#64748B] focus:outline-none focus:ring-2 transition-colors ${
          error
            ? "border-[#DC2626] focus:border-[#DC2626] focus:ring-[#DC2626]/20"
            : "border-[#E2E8F0] focus:border-[#059669] focus:ring-[#059669]/20"
        } ${className}`}
        {...props}
      />
      {error && <p className="text-[13px] text-[#DC2626]">{error}</p>}
    </div>
  );
}

interface TextareaProps
  extends React.TextareaHTMLAttributes<HTMLTextAreaElement> {
  label?: string;
  error?: string;
}

export function Textarea({
  label,
  error,
  id,
  className = "",
  ...props
}: TextareaProps) {
  return (
    <div className="space-y-1.5">
      {label && (
        <label
          htmlFor={id}
          className="block text-sm font-medium text-[#0F172A]"
        >
          {label}
        </label>
      )}
      <textarea
        id={id}
        className={`min-h-[96px] w-full rounded-[8px] border bg-white p-3 text-sm text-[#0F172A] placeholder:text-[#64748B] focus:outline-none focus:ring-2 transition-colors ${
          error
            ? "border-[#DC2626] focus:border-[#DC2626] focus:ring-[#DC2626]/20"
            : "border-[#E2E8F0] focus:border-[#059669] focus:ring-[#059669]/20"
        } ${className}`}
        {...props}
      />
      {error && <p className="text-[13px] text-[#DC2626]">{error}</p>}
    </div>
  );
}

interface SelectProps extends React.SelectHTMLAttributes<HTMLSelectElement> {
  label?: string;
  error?: string;
}

export function Select({
  label,
  error,
  id,
  className = "",
  children,
  ...props
}: SelectProps) {
  return (
    <div className="space-y-1.5">
      {label && (
        <label
          htmlFor={id}
          className="block text-sm font-medium text-[#0F172A]"
        >
          {label}
        </label>
      )}
      <select
        id={id}
        className={`h-[44px] w-full rounded-[8px] border bg-white px-3 text-sm text-[#0F172A] focus:outline-none focus:ring-2 transition-colors ${
          error
            ? "border-[#DC2626] focus:border-[#DC2626] focus:ring-[#DC2626]/20"
            : "border-[#E2E8F0] focus:border-[#059669] focus:ring-[#059669]/20"
        } ${className}`}
        {...props}
      >
        {children}
      </select>
      {error && <p className="text-[13px] text-[#DC2626]">{error}</p>}
    </div>
  );
}
