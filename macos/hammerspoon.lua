local pushWindowKeys =  {"cmd", "ctrl"}
local moveWindowToAnotherMonitorKey = {"cmd", "ctrl", "alt"}

hs.window.animationDuration = 0

hs.hotkey.bind(pushWindowKeys, "Left", function ()
  local window = hs.window.focusedWindow()
  local frame = window:frame()
  local maxFrame = window:screen():frame()

  frame.x = maxFrame.x
  frame.y = maxFrame.y
  frame.w = maxFrame.w / 2
  frame.h = maxFrame.h

  window:setFrame(frame)
end)

hs.hotkey.bind(pushWindowKeys, "Right", function ()
  local window = hs.window.focusedWindow()
  local frame = window:frame()
  local maxFrame = window:screen():frame()

  frame.x = maxFrame.w / 2
  frame.y = maxFrame.y
  frame.w = maxFrame.w / 2
  frame.h = maxFrame.h

  window:setFrame(frame)
end)

hs.hotkey.bind(pushWindowKeys, "Up", function ()
  local window = hs.window.focusedWindow()
  local frame = window:frame()
  local maxFrame = window:screen():frame()

  frame.x = maxFrame.x
  frame.y = maxFrame.y
  frame.w = maxFrame.w
  frame.h = maxFrame.h / 2

  window:setFrame(frame)
end)

hs.hotkey.bind(pushWindowKeys, "Down", function ()
  local window = hs.window.focusedWindow()
  local frame = window:frame()
  local maxFrame = window:screen():frame()

  frame.x = maxFrame.x
  frame.y = maxFrame.h / 2
  frame.w = maxFrame.w
  frame.h = maxFrame.h / 2

  window:setFrame(frame)
end)

hs.hotkey.bind(pushWindowKeys, "M", function ()
  local window = hs.window.focusedWindow()
  local frame = window:frame()
  local maxFrame = window:screen():frame()

  frame.x = maxFrame.x
  frame.y = maxFrame.y
  frame.w = maxFrame.w
  frame.h = maxFrame.h

  window:setFrame(frame)
end)

-- The arrow key is the direction the window goes: Up moves it to the monitor above, Left to the
-- monitor on the left, and so on. The monitors are placed as System Settings > Displays >
-- Arrange shows them. When there is no monitor in that direction, the screen is nil and the
-- window stays where it is.
--
-- Only a monitor that lines up with the current one on that side counts. Without this,
-- Hammerspoon only compares the middle points, so a monitor above whose middle is a little to
-- the right would also count as "on the right".
hs.screen.strictScreenInDirection = true

hs.hotkey.bind(moveWindowToAnotherMonitorKey, "Up", function ()
  local window = hs.window.focusedWindow()
  local screenAbove = window:screen():toNorth()

  if screenAbove == nil then
    return
  end

  window:moveToScreen(screenAbove)
end)

hs.hotkey.bind(moveWindowToAnotherMonitorKey, "Down", function ()
  local window = hs.window.focusedWindow()
  local screenBelow = window:screen():toSouth()

  if screenBelow == nil then
    return
  end

  window:moveToScreen(screenBelow)
end)

hs.hotkey.bind(moveWindowToAnotherMonitorKey, "Left", function ()
  local window = hs.window.focusedWindow()
  local screenOnTheLeft = window:screen():toWest()

  if screenOnTheLeft == nil then
    return
  end

  window:moveToScreen(screenOnTheLeft)
end)

hs.hotkey.bind(moveWindowToAnotherMonitorKey, "Right", function ()
  local window = hs.window.focusedWindow()
  local screenOnTheRight = window:screen():toEast()

  if screenOnTheRight == nil then
    return
  end

  window:moveToScreen(screenOnTheRight)
end)

