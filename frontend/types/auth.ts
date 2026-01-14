export interface LastAnalysisResult {
    form_resume: string
    form_job_description: string
    score:           number
    missing_keywords:  string[]|null
    ai_suggestions:    string
    optimized_resume: string
}

export interface User {
    id: string
    email: string
    username: string
    credits: number
    daily_credits: number
    last_analysis_result: LastAnalysisResult|null
}