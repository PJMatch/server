import { Input, Select } from '../ui';
import type { SecurityQuestion } from '../../services/securityQuestions';

export interface SecurityQuestionChoice {
  questionId: string;
  answer: string;
}

interface SecurityQuestionsFieldsProps {
  mode: 'select' | 'answer';
  catalog?: SecurityQuestion[];
  questions?: SecurityQuestion[];
  values: SecurityQuestionChoice[];
  onChange: (values: SecurityQuestionChoice[]) => void;
  errors?: string[];
}

export default function SecurityQuestionsFields({
  mode,
  catalog = [],
  questions = [],
  values,
  onChange,
  errors = [],
}: SecurityQuestionsFieldsProps) {
  const update = (index: number, patch: Partial<SecurityQuestionChoice>) => {
    const next = values.map((item, i) => (i === index ? { ...item, ...patch } : item));
    onChange(next);
  };

  if (mode === 'answer') {
    return (
      <div className="flex flex-col gap-5">
        {questions.map((question, index) => (
          <Input
            key={question.id}
            label={question.text}
            type="text"
            autoComplete="off"
            placeholder="Twoja odpowiedź"
            value={values[index]?.answer ?? ''}
            onChange={(e) => update(index, { questionId: question.id, answer: e.target.value })}
            error={errors[index]}
          />
        ))}
      </div>
    );
  }

  return (
    <div className="flex flex-col gap-5">
      {values.map((value, index) => (
        <div key={index} className="flex flex-col gap-5">
          <Select
            label={`Pytanie bezpieczeństwa ${index + 1}`}
            placeholder="Wybierz pytanie"
            value={value.questionId}
            onChange={(e) => update(index, { questionId: e.target.value })}
            error={errors[index]}
            options={catalog.map((q) => ({
              value: q.id,
              label: q.text,
              disabled: values.some((other, otherIndex) => otherIndex !== index && other.questionId === q.id),
            }))}
          />
          <Input
            label={`Odpowiedź ${index + 1}`}
            type="text"
            autoComplete="off"
            placeholder="Wpisz odpowiedź"
            value={value.answer}
            onChange={(e) => update(index, { answer: e.target.value })}
            error={errors[index + values.length]}
          />
        </div>
      ))}
    </div>
  );
}
