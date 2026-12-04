import React, { useEffect, useState } from 'react';
import { apiRequest } from '../api/client';
import { Batch, UserProfile } from '../types';

interface Props {
  batches: Batch[];
  onSuccess: (token: string, user: UserProfile) => void;
  onGoLogin: () => void;
  onToast: (msg: string, type?: 'info' | 'success' | 'error') => void;
}

interface CountryPhoneOption {
  code: string;
  label: string;
  minDigits: number;
  maxDigits: number;
  placeholder: string;
}

const COUNTRY_PHONE_OPTIONS: CountryPhoneOption[] = [
  { code: '+91', label: 'IN (+91)', minDigits: 10, maxDigits: 10, placeholder: '10-digit number' },
  { code: '+971', label: 'AE (+971)', minDigits: 9, maxDigits: 9, placeholder: '9-digit number' },
  { code: '+966', label: 'SA (+966)', minDigits: 9, maxDigits: 9, placeholder: '9-digit number' },
  { code: '+974', label: 'QA (+974)', minDigits: 8, maxDigits: 8, placeholder: '8-digit number' },
  { code: '+968', label: 'OM (+968)', minDigits: 8, maxDigits: 8, placeholder: '8-digit number' },
  { code: '+965', label: 'KW (+965)', minDigits: 8, maxDigits: 8, placeholder: '8-digit number' },
  { code: '+973', label: 'BH (+973)', minDigits: 8, maxDigits: 8, placeholder: '8-digit number' },
  { code: '+1', label: 'US (+1)', minDigits: 10, maxDigits: 10, placeholder: '10-digit number' },
  { code: '+44', label: 'UK (+44)', minDigits: 10, maxDigits: 10, placeholder: '10-digit number' },
  { code: '+65', label: 'SG (+65)', minDigits: 8, maxDigits: 8, placeholder: '8-digit number' },
  { code: '+61', label: 'AU (+61)', minDigits: 9, maxDigits: 9, placeholder: '9-digit number' },
  { code: '+49', label: 'DE (+49)', minDigits: 10, maxDigits: 11, placeholder: '10–11 digit number' },
];

export const SignupPage: React.FC<Props> = ({ batches, onSuccess, onGoLogin, onToast }) => {
  const [localBatches, setLocalBatches] = useState<Batch[]>(batches);
  const [isExisting, setIsExisting] = useState(true);
  const [name, setName] = useState('');
  const [email, setEmail] = useState('');
  const [countryCode, setCountryCode] = useState('+91');
  const [phone, setPhone] = useState('');
  const [batchId, setBatchId] = useState('');
  const [batchInput, setBatchInput] = useState('');
  const [batchDropdownOpen, setBatchDropdownOpen] = useState(false);
  const [password, setPassword] = useState('');
  const [confirmPassword, setConfirmPassword] = useState('');
  const [showPass, setShowPass] = useState(false);
  const [showConfirmPass, setShowConfirmPass] = useState(false);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    setLocalBatches(batches);
  }, [batches]);

  useEffect(() => {
    apiRequest<{ batches: Batch[] }>('/batches')
      .then((res) => {
        if (res.batches) setLocalBatches(res.batches);
      })
      .catch(() => {
        // Ignore if offline; keep passed batches
      });
  }, []);

  const hasMinLen = password.length >= 8;
  const hasLetter = /[a-zA-Z]/.test(password);
  const hasNumber = /[0-9]/.test(password);
  const hasSpecial = /[^A-Za-z0-9\s]/.test(password);
  const hasNoSpaces = !/\s/.test(password);
  const passwordsMatch = password.length > 0 && password === confirmPassword;
  const passwordValid = hasMinLen && hasLetter && hasNumber && hasSpecial && hasNoSpaces;
  const strengthScore = [hasMinLen, hasLetter, hasNumber, hasSpecial].filter(Boolean).length;
  const strengthBarColor =
    strengthScore <= 1
      ? 'bg-rose-500'
      : strengthScore === 2
      ? 'bg-amber-500'
      : strengthScore === 3
      ? 'bg-sky-500'
      : 'bg-emerald-500';

  const selectedCountry =
    COUNTRY_PHONE_OPTIONS.find((c) => c.code === countryCode) || COUNTRY_PHONE_OPTIONS[0];
  const phoneValid =
    phone.length >= selectedCountry.minDigits && phone.length <= selectedCountry.maxDigits;

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    if (!phoneValid) {
      const expected =
        selectedCountry.minDigits === selectedCountry.maxDigits
          ? `${selectedCountry.minDigits}`
          : `${selectedCountry.minDigits}–${selectedCountry.maxDigits}`;
      onToast(`Mobile number for ${selectedCountry.code} must be ${expected} digits.`, 'error');
      return;
    }
    if (!passwordValid) {
      onToast('Password must be 8+ characters with letters, numbers, and a special character (no spaces).', 'error');
      return;
    }
    if (password !== confirmPassword) {
      onToast('Passwords do not match.', 'error');
      return;
    }

    setLoading(true);
    try {
      const res = await apiRequest<{ token: string; user: UserProfile }>('/auth/signup', {
        method: 'POST',
        body: JSON.stringify({
          name,
          email,
          country_code: countryCode,
          phone,
          batch_id: batchId,
          batch_name: batchInput,
          password,
          is_existing_coordinator: isExisting,
        }),
      });
      onToast(
        res.user.status === 'APPROVED'
          ? 'Welcome to the Coordinator Dashboard!'
          : 'Application submitted for Admin approval.',
        'success'
      );
      onSuccess(res.token, res.user);
    } catch (err: any) {
      onToast(err.message || 'Registration failed.', 'error');
    } finally {
      setLoading(false);
    }
  }

  return (
    <main className="w-full bg-[#090b10] min-h-screen flex items-center justify-center p-4 lg:p-8">
      <div className="w-full max-w-6xl mx-auto grid grid-cols-1 lg:grid-cols-12 rounded-2xl overflow-hidden border border-slate-800/80 bg-[#0d1017] shadow-2xl shadow-black/80">
        {/* Left Hero */}
        <div className="lg:col-span-5 relative bg-[#0a0d14] text-white p-8 lg:p-10 flex flex-col border-b lg:border-b-0 lg:border-r border-slate-800/80 overflow-hidden justify-center">
          <div className="absolute -top-24 -left-24 w-80 h-80 bg-indigo-600/10 rounded-full blur-3xl pointer-events-none" />
          <div className="absolute -bottom-20 -right-20 w-80 h-80 bg-blue-600/10 rounded-full blur-3xl pointer-events-none" />
          <div className="relative z-10">
            <div className="flex items-center gap-3 mb-6">
              <div className="w-10 h-10 rounded-lg bg-indigo-500/15 border border-indigo-500/30 flex items-center justify-center text-indigo-400">
                <span className="material-symbols-outlined text-2xl">hub</span>
              </div>
              <div className="text-xs font-semibold uppercase tracking-widest text-indigo-400">
                STUDENT COORDINATOR PORTAL
              </div>
            </div>
            <h1 className="font-display text-2xl sm:text-3xl lg:text-[34px] text-white font-bold leading-tight tracking-tight mb-4">
              Lead, Mentor, and Inspire the Next Academic Cohort.
            </h1>
          </div>
        </div>

        {/* Right Form */}
        <div className="lg:col-span-7 bg-[#0d1017] p-6 lg:p-8 flex flex-col justify-between">
          <div className="max-w-xl w-full mx-auto">
            <div className="pb-3 mb-4 border-b border-slate-800/60">
              <span className="text-indigo-400 font-bold uppercase tracking-wider text-[11px]">Onboarding</span>
              <h2 className="font-display text-lg sm:text-xl font-bold text-white mt-0.5">
                Coordinator Onboarding
              </h2>
            </div>

            <div className="mb-5">
              <label className="block text-slate-200 text-xs sm:text-sm font-semibold mb-2">
                1. Are you already a Foundation Coordinator?
              </label>
              <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
                <button
                  type="button"
                  onClick={() => setIsExisting(true)}
                  className={`text-left p-3.5 rounded-xl transition-all border ${
                    isExisting
                      ? 'bg-[#121622] border-2 border-indigo-500 shadow-md shadow-indigo-950/20'
                      : 'bg-[#10141e] border-slate-800 opacity-80 hover:opacity-100'
                  }`}
                >
                  <div className="flex items-center justify-between mb-2">
                    <span className="p-2 rounded-lg bg-indigo-500/20 text-indigo-400 border border-indigo-500/30 material-symbols-outlined text-lg">
                      history_edu
                    </span>
                    <span
                      className={`w-5 h-5 rounded-full flex items-center justify-center text-xs ${
                        isExisting ? 'bg-indigo-500 text-white' : 'bg-slate-800 text-transparent border border-slate-700'
                      }`}
                    >
                      <span className="material-symbols-outlined text-[13px] font-bold">check</span>
                    </span>
                  </div>
                  <h3 className="text-white text-xs sm:text-sm font-semibold mb-1">Yes, Existing Coordinator</h3>
                  <p className="text-slate-400 text-xs leading-relaxed">
                    I'm already a Foundation Coordinator and have previously taken exams.
                  </p>
                </button>

                <button
                  type="button"
                  onClick={() => setIsExisting(false)}
                  className={`text-left p-3.5 rounded-xl transition-all border ${
                    !isExisting
                      ? 'bg-[#121622] border-2 border-indigo-500 shadow-md shadow-indigo-950/20'
                      : 'bg-[#10141e] border-slate-800 opacity-80 hover:opacity-100'
                  }`}
                >
                  <div className="flex items-center justify-between mb-2">
                    <span className="p-2 rounded-lg bg-slate-800/80 text-slate-400 border border-slate-700/60 material-symbols-outlined text-lg">
                      school
                    </span>
                    <span
                      className={`w-5 h-5 rounded-full flex items-center justify-center text-xs ${
                        !isExisting ? 'bg-indigo-500 text-white' : 'bg-slate-800 text-transparent border border-slate-700'
                      }`}
                    >
                      <span className="material-symbols-outlined text-[13px] font-bold">check</span>
                    </span>
                  </div>
                  <h3 className="text-white text-xs sm:text-sm font-semibold mb-1">No, First-Time Applicant</h3>
                  <p className="text-slate-400 text-xs leading-relaxed">
                    I'm taking the coordinator examination for the first time.
                  </p>
                </button>
              </div>
            </div>

            <label className="block text-slate-200 text-xs sm:text-sm font-semibold mb-2">
              2. Candidate Details
            </label>
            <form className="space-y-3" onSubmit={handleSubmit}>
              <div>
                <label className="block text-slate-300 text-xs font-medium mb-1">
                  Full Name <span className="text-rose-400">*</span>
                </label>
                <input
                  type="text"
                  required
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  placeholder="Full Name"
                  className="w-full px-3.5 py-2.5 rounded-lg bg-[#121622] border border-slate-800 text-slate-100 text-sm placeholder:text-slate-500 focus:border-indigo-500 focus:ring-1 focus:ring-indigo-500"
                />
              </div>

              <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
                <div>
                  <label className="block text-slate-300 text-xs font-medium mb-1">
                    Email <span className="text-rose-400">*</span>
                  </label>
                  <input
                    type="email"
                    required
                    value={email}
                    onChange={(e) => setEmail(e.target.value)}
                    placeholder="you@gmail.com"
                    className="w-full px-3.5 py-2.5 rounded-lg bg-[#121622] border border-slate-800 text-slate-100 text-sm placeholder:text-slate-500 focus:border-indigo-500 focus:ring-1 focus:ring-indigo-500"
                  />
                </div>
                <div>
                  <label className="block text-slate-300 text-xs font-medium mb-1">
                    Mobile Number <span className="text-rose-400">*</span>
                  </label>
                  <div className="flex gap-2">
                    <select
                      aria-label="Country code"
                      value={countryCode}
                      onChange={(e) => {
                        const nextCode = e.target.value;
                        setCountryCode(nextCode);
                        const nextRule =
                          COUNTRY_PHONE_OPTIONS.find((c) => c.code === nextCode) || COUNTRY_PHONE_OPTIONS[0];
                        setPhone((prev) => prev.replace(/\D/g, '').slice(0, nextRule.maxDigits));
                      }}
                      className="w-28 shrink-0 px-2 py-2.5 rounded-lg bg-[#121622] border border-slate-800 text-slate-100 text-xs focus:border-indigo-500 focus:ring-1 focus:ring-indigo-500"
                    >
                      {COUNTRY_PHONE_OPTIONS.map((c) => (
                        <option key={c.code} value={c.code} className="bg-[#121622] text-slate-200">
                          {c.label}
                        </option>
                      ))}
                    </select>
                    <input
                      type="tel"
                      inputMode="numeric"
                      required
                      minLength={selectedCountry.minDigits}
                      maxLength={selectedCountry.maxDigits}
                      value={phone}
                      onChange={(e) => {
                        const digits = e.target.value.replace(/\D/g, '').slice(0, selectedCountry.maxDigits);
                        setPhone(digits);
                      }}
                      placeholder={selectedCountry.placeholder}
                      className="w-full px-3.5 py-2.5 rounded-lg bg-[#121622] border border-slate-800 text-slate-100 text-sm placeholder:text-slate-500 focus:border-indigo-500 focus:ring-1 focus:ring-indigo-500"
                    />
                  </div>
                </div>
              </div>

              <div className="relative">
                <label className="block text-slate-300 text-xs font-medium mb-1">
                  Batch <span className="text-rose-400">*</span>
                </label>
                <div className="relative">
                  <input
                    type="text"
                    required
                    pattern="[A-Z0-9]{2,}"
                    title="Uppercase letters and numbers only, no spaces (min 2 characters)"
                    value={batchInput}
                    onFocus={() => setBatchDropdownOpen(true)}
                    onBlur={() => setTimeout(() => setBatchDropdownOpen(false), 150)}
                    onChange={(e) => {
                      const formatted = e.target.value.toUpperCase().replace(/[^A-Z0-9]/g, '');
                      setBatchInput(formatted);
                      const matched = localBatches.find((b) => b.batch_name.toUpperCase() === formatted);
                      setBatchId(matched ? matched.id : '');
                      setBatchDropdownOpen(true);
                    }}
                    placeholder="Select or type batch (e.g. FP138)"
                    className="w-full pl-3.5 pr-9 py-2.5 rounded-lg bg-[#121622] border border-slate-800 text-slate-100 text-sm focus:border-indigo-500 focus:ring-1 focus:ring-indigo-500 uppercase"
                  />
                  <button
                    type="button"
                    tabIndex={-1}
                    onMouseDown={(e) => {
                      e.preventDefault();
                      setBatchDropdownOpen((prev) => !prev);
                    }}
                    className="absolute right-2.5 top-1/2 -translate-y-1/2 text-slate-400 hover:text-white p-0.5"
                  >
                    <span className="material-symbols-outlined text-[18px]">
                      {batchDropdownOpen ? 'expand_less' : 'expand_more'}
                    </span>
                  </button>
                </div>
                {batchDropdownOpen && (
                  <div className="absolute z-20 left-0 right-0 mt-1 max-h-48 overflow-y-auto rounded-lg bg-[#121622] border border-slate-700 shadow-xl py-1">
                    {localBatches
                      .filter(
                        (b) =>
                          !batchInput.trim() ||
                          b.batch_name.toUpperCase().includes(batchInput.trim().toUpperCase())
                      )
                      .map((b) => (
                        <button
                          key={b.id}
                          type="button"
                          onMouseDown={(e) => {
                            e.preventDefault();
                            setBatchId(b.id);
                            setBatchInput(b.batch_name);
                            setBatchDropdownOpen(false);
                          }}
                          className={`w-full text-left px-3.5 py-2 text-xs transition-colors ${
                            batchInput.toUpperCase() === b.batch_name.toUpperCase()
                              ? 'bg-indigo-600/20 text-indigo-300 font-semibold'
                              : 'text-slate-200 hover:bg-slate-800'
                          }`}
                        >
                          {b.batch_name}
                        </button>
                      ))}
                    {batchInput.trim().length >= 2 &&
                      !localBatches.some(
                        (b) => b.batch_name.toUpperCase() === batchInput.trim().toUpperCase()
                      ) && (
                        <button
                          type="button"
                          onMouseDown={(e) => {
                            e.preventDefault();
                            setBatchId('');
                            setBatchDropdownOpen(false);
                          }}
                          className="w-full text-left px-3.5 py-2 text-[11px] text-slate-400 hover:bg-slate-800 border-t border-slate-800"
                        >
                          Use custom batch: <strong className="text-white">{batchInput.trim()}</strong>
                        </button>
                      )}
                  </div>
                )}
              </div>

              <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
                <div>
                  <label className="block text-slate-300 text-xs font-medium mb-1">
                    Portal Password <span className="text-rose-400">*</span>
                  </label>
                  <div className="relative">
                    <input
                      type={showPass ? 'text' : 'password'}
                      minLength={8}
                      required
                      value={password}
                      onChange={(e) => setPassword(e.target.value)}
                      placeholder="Min 8 characters"
                      className="w-full px-3.5 pr-10 py-2.5 rounded-lg bg-[#121622] border border-slate-800 text-slate-100 text-sm placeholder:text-slate-500 focus:border-indigo-500 focus:ring-1 focus:ring-indigo-500"
                    />
                    <button
                      type="button"
                      onClick={() => setShowPass(!showPass)}
                      className="absolute right-2.5 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-200"
                    >
                      <span className="material-symbols-outlined text-lg">
                        {showPass ? 'visibility_off' : 'visibility'}
                      </span>
                    </button>
                  </div>
                </div>
                <div>
                  <label className="block text-slate-300 text-xs font-medium mb-1">
                    Confirm Password <span className="text-rose-400">*</span>
                  </label>
                  <div className="relative">
                    <input
                      type={showConfirmPass ? 'text' : 'password'}
                      minLength={8}
                      required
                      value={confirmPassword}
                      onChange={(e) => setConfirmPassword(e.target.value)}
                      placeholder="Confirm password"
                      className="w-full px-3.5 pr-10 py-2.5 rounded-lg bg-[#121622] border border-slate-800 text-slate-100 text-sm placeholder:text-slate-500 focus:border-indigo-500 focus:ring-1 focus:ring-indigo-500"
                    />
                    <button
                      type="button"
                      onClick={() => setShowConfirmPass(!showConfirmPass)}
                      className="absolute right-2.5 top-1/2 -translate-y-1/2 text-slate-400 hover:text-slate-200"
                    >
                      <span className="material-symbols-outlined text-lg">
                        {showConfirmPass ? 'visibility_off' : 'visibility'}
                      </span>
                    </button>
                  </div>
                </div>
              </div>

              {password.length > 0 && (
                <div className="space-y-2 pt-1">
                  <div className="flex items-center gap-1.5" aria-label="Password strength">
                    {[0, 1, 2, 3].map((idx) => (
                      <div
                        key={idx}
                        className={`h-1.5 flex-1 rounded-full transition-colors duration-200 ${
                          idx < strengthScore ? strengthBarColor : 'bg-slate-800'
                        }`}
                      />
                    ))}
                  </div>
                  <div className="grid grid-cols-2 sm:grid-cols-4 gap-2">
                    {[
                      { ok: hasMinLen, label: '8+ characters' },
                      { ok: hasLetter, label: 'Letters (A–Z)' },
                      { ok: hasNumber, label: 'Numbers (0–9)' },
                      { ok: hasSpecial, label: 'Special char (!@#)' },
                    ].map((rule) => (
                      <div
                        key={rule.label}
                        className={`flex items-center gap-1.5 text-[11px] transition-colors ${
                          rule.ok ? 'text-emerald-400' : 'text-slate-500'
                        }`}
                      >
                        <span className="material-symbols-outlined text-[15px]">
                          {rule.ok ? 'check_circle' : 'radio_button_unchecked'}
                        </span>
                        <span>{rule.label}</span>
                      </div>
                    ))}
                  </div>
                </div>
              )}
              {confirmPassword.length > 0 && (
                <div
                  className={`flex items-center gap-1.5 text-[11px] ${
                    passwordsMatch ? 'text-emerald-400' : 'text-rose-400'
                  }`}
                >
                  <span className="material-symbols-outlined text-[15px]">
                    {passwordsMatch ? 'check_circle' : 'cancel'}
                  </span>
                  <span>{passwordsMatch ? 'Passwords match' : 'Passwords do not match'}</span>
                </div>
              )}

              <div className="pt-2">
                <button
                  type="submit"
                  disabled={loading}
                  className="w-full py-2.5 px-6 rounded-lg bg-indigo-600 hover:bg-indigo-500 disabled:opacity-50 text-white text-sm font-semibold shadow-lg shadow-indigo-600/25 flex items-center justify-center gap-2 transition-all"
                >
                  <span>{loading ? 'Submitting...' : 'Submit Coordinator Application'}</span>
                  <span className="material-symbols-outlined text-lg">arrow_forward</span>
                </button>
              </div>
            </form>

            <div className="mt-4 pt-4 border-t border-slate-800/60 flex items-center justify-between text-xs text-slate-400">
              <span>Already registered or Admin?</span>
              <button onClick={onGoLogin} className="font-semibold text-indigo-400 hover:underline">
                Sign In
              </button>
            </div>
          </div>
        </div>
      </div>
    </main>
  );
};
