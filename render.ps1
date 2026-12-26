# Input/output paths are provided as environment variables, never as script text.
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Runtime.WindowsRuntime
$null = [Windows.Storage.StorageFile,Windows.Storage,ContentType=WindowsRuntime]
$null = [Windows.Data.Pdf.PdfDocument,Windows.Data.Pdf,ContentType=WindowsRuntime]
$null = [Windows.Data.Pdf.PdfPageRenderOptions,Windows.Data.Pdf,ContentType=WindowsRuntime]
$null = [Windows.Graphics.Imaging.BitmapEncoder,Windows.Graphics.Imaging,ContentType=WindowsRuntime]
$null = [Windows.Storage.Streams.InMemoryRandomAccessStream,Windows.Storage.Streams,ContentType=WindowsRuntime]
$asTask = [System.WindowsRuntimeSystemExtensions].GetMethods() | Where-Object {
    $_.Name -eq 'AsTask' -and $_.IsGenericMethodDefinition -and
    $_.GetParameters().Count -eq 1 -and $_.GetParameters()[0].ParameterType.Name -eq 'IAsyncOperation`1'
} | Select-Object -First 1
function Resolve-WinRTResult($operation, [Type]$type) {
    $task = $asTask.MakeGenericMethod($type).Invoke($null, @($operation))
    return $task.GetAwaiter().GetResult()
}
$file = Resolve-WinRTResult ([Windows.Storage.StorageFile]::GetFileFromPathAsync($env:BU_PDF)) ([Windows.Storage.StorageFile])
$pdf = Resolve-WinRTResult ([Windows.Data.Pdf.PdfDocument]::LoadFromFileAsync($file)) ([Windows.Data.Pdf.PdfDocument])
if ($pdf.PageCount -lt 1 -or $pdf.PageCount -gt 500) { throw 'Invalid page count' }
$options = [Windows.Data.Pdf.PdfPageRenderOptions]::new()
$options.BitmapEncoderId = [Windows.Graphics.Imaging.BitmapEncoder]::PngEncoderId
for ($i = 0; $i -lt $pdf.PageCount; $i++) {
    $page = $pdf.GetPage($i)
    $memory = [Windows.Storage.Streams.InMemoryRandomAccessStream]::new()
    try {
        $scale = 1920.0 / [Math]::Max([double]$page.Size.Width, [double]$page.Size.Height)
        $options.DestinationWidth = [uint32][Math]::Max(1.0, [Math]::Round($page.Size.Width * $scale))
        $options.DestinationHeight = [uint32][Math]::Max(1.0, [Math]::Round($page.Size.Height * $scale))
        $action = $page.RenderToStreamAsync($memory, $options)
        [System.WindowsRuntimeSystemExtensions]::AsTask($action).GetAwaiter().GetResult()
        $memory.Seek(0)
        $output = [IO.File]::Create([IO.Path]::Combine($env:BU_PAGES, ('page-{0:D4}.png' -f ($i+1))))
        try { [IO.WindowsRuntimeStreamExtensions]::AsStreamForRead($memory).CopyTo($output) }
        finally { $output.Dispose() }
    } finally {
        $memory.Dispose()
        $page.Dispose()
    }
}
