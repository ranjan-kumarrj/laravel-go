<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="utf-8">
    <meta name="viewport" content="width=device-width, initial-scale=1">
    <title>@yield('title', 'Tasks')</title>
    <style>
        :root { color-scheme: light; font-family: system-ui, sans-serif; color: #1f2937; background: #f3f4f6; }
        body { margin: 0; }
        main { max-width: 900px; margin: 40px auto; padding: 28px; background: white; border-radius: 10px; box-shadow: 0 2px 12px #0001; }
        h1 { margin-top: 0; }
        a { color: #1d4ed8; }
        .toolbar, .actions { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; }
        .toolbar { justify-content: space-between; margin-bottom: 18px; }
        table { width: 100%; border-collapse: collapse; }
        th, td { padding: 12px; border-bottom: 1px solid #e5e7eb; text-align: left; }
        th { background: #f9fafb; }
        button, .button { display: inline-block; border: 0; border-radius: 5px; padding: 8px 12px; color: white; background: #2563eb; text-decoration: none; cursor: pointer; font: inherit; }
        .secondary { background: #4b5563; }
        .success { background: #15803d; }
        .danger { background: #b91c1c; }
        input[type="text"] { box-sizing: border-box; width: 100%; max-width: 520px; padding: 10px; border: 1px solid #9ca3af; border-radius: 5px; }
        label { display: block; margin: 14px 0 6px; }
        .error { color: #b91c1c; }
        .notice { padding: 10px 12px; margin-bottom: 16px; background: #dcfce7; border-radius: 5px; }
        form.inline { display: inline; }
        @media (max-width: 650px) { main { margin: 12px; padding: 18px; overflow-x: auto; } }
    </style>
</head>
<body>
<main>
    @if (session('status'))
        <div class="notice">{{ session('status') }}</div>
    @endif
    @yield('content')
</main>
</body>
</html>
